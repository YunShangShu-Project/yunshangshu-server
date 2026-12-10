package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strings"
	"sync"
	"time"

	"yunshanghua/internal/config"
)

type WeChatClient interface {
	IsConfigured() bool
	Code2Session(ctx context.Context, code string) (string, error)
	SendDispatchNotification(ctx context.Context, msg DispatchNotifyPayload) (bool, error)
}

// WeChatAPIError 封装微信接口返回的业务错误码，便于识别 43101（用户无可用订阅额度/拒绝接收）等状态。
type WeChatAPIError struct {
	ErrCode int
	ErrMsg  string
}

func (e *WeChatAPIError) Error() string {
	return fmt.Sprintf("wechat subscribe send error %d: %s", e.ErrCode, e.ErrMsg)
}

func (e *WeChatAPIError) IsQuotaExhausted() bool {
	return e != nil && e.ErrCode == 43101
}

type DispatchNotifyPayload struct {
	OpenID       string
	Content      string // 提醒内容 -> thing2
	Remark       string // 备注 -> thing4
	CreatedTime  string // 创建日期 -> time9 (YYYY-MM-DD HH:mm)
	DueTime      string // 到期日期 -> time3 (YYYY-MM-DD HH:mm)
	AssigneeName string // 事件执行人 -> thing18
	PagePath     string
}

type weChatClient struct {
	cfg        config.WeChatConfig
	httpClient *http.Client

	mu          sync.Mutex
	accessToken string
	tokenExpire time.Time
}

func NewWeChatClient(cfg config.WeChatConfig) WeChatClient {
	return &weChatClient{
		cfg: cfg,
		httpClient: &http.Client{
			Timeout: 8 * time.Second,
		},
	}
}

func (w *weChatClient) IsConfigured() bool {
	return w.cfg.IsConfigured()
}

type code2SessionResp struct {
	OpenID     string `json:"openid"`
	SessionKey string `json:"session_key"`
	ErrCode    int    `json:"errcode"`
	ErrMsg     string `json:"errmsg"`
}

func (w *weChatClient) Code2Session(ctx context.Context, code string) (string, error) {
	if !w.IsConfigured() || code == "" {
		return "", nil
	}

	endpoint := fmt.Sprintf(
		"https://api.weixin.qq.com/sns/jscode2session?appid=%s&secret=%s&js_code=%s&grant_type=authorization_code",
		url.QueryEscape(w.cfg.AppID),
		url.QueryEscape(w.cfg.AppSecret),
		url.QueryEscape(code),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}

	resp, err := w.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result code2SessionResp
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if result.ErrCode != 0 {
		return "", fmt.Errorf("wechat jscode2session error %d: %s", result.ErrCode, result.ErrMsg)
	}
	return result.OpenID, nil
}

type accessTokenResp struct {
	AccessToken string `json:"access_token"`
	ExpiresIn   int    `json:"expires_in"`
	ErrCode     int    `json:"errcode"`
	ErrMsg      string `json:"errmsg"`
}

func (w *weChatClient) getAccessToken(ctx context.Context) (string, error) {
	w.mu.Lock()
	if w.accessToken != "" && time.Now().Before(w.tokenExpire) {
		token := w.accessToken
		w.mu.Unlock()
		return token, nil
	}
	w.mu.Unlock()

	endpoint := fmt.Sprintf(
		"https://api.weixin.qq.com/cgi-bin/token?grant_type=client_credential&appid=%s&secret=%s",
		url.QueryEscape(w.cfg.AppID),
		url.QueryEscape(w.cfg.AppSecret),
	)

	req, err := http.NewRequestWithContext(ctx, http.MethodGet, endpoint, nil)
	if err != nil {
		return "", err
	}

	resp, err := w.httpClient.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	var result accessTokenResp
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return "", err
	}
	if result.ErrCode != 0 || result.AccessToken == "" {
		return "", fmt.Errorf("wechat token error %d: %s", result.ErrCode, result.ErrMsg)
	}

	ttl := time.Duration(result.ExpiresIn-300) * time.Second
	if ttl < time.Minute {
		ttl = time.Minute
	}

	w.mu.Lock()
	w.accessToken = result.AccessToken
	w.tokenExpire = time.Now().Add(ttl)
	w.mu.Unlock()

	return result.AccessToken, nil
}

type subscribeResp struct {
	ErrCode int    `json:"errcode"`
	ErrMsg  string `json:"errmsg"`
}

// buildDispatchSubscribeData 构造微信「待办事项提醒（模板编号 4890）」的字段映射：
// thing2: 提醒内容, thing4: 备注, time9: 创建日期, time3: 到期日期, thing18: 事件执行人
func buildDispatchSubscribeData(msg DispatchNotifyPayload) map[string]map[string]string {
	content := cleanTemplateText(msg.Content, "新待办事项")
	remark := cleanTemplateText(msg.Remark, "请及时查看并确认")
	assignee := cleanTemplateText(msg.AssigneeName, "团队成员")

	return map[string]map[string]string{
		"thing2":  {"value": truncateRunes(content, 20)},
		"thing4":  {"value": truncateRunes(remark, 20)},
		"time9":   {"value": strings.TrimSpace(msg.CreatedTime)},
		"time3":   {"value": strings.TrimSpace(msg.DueTime)},
		"thing18": {"value": truncateRunes(assignee, 20)},
	}
}

func cleanTemplateText(s, fallback string) string {
	cleaned := strings.TrimSpace(strings.NewReplacer("\r\n", " ", "\n", " ", "\r", " ").Replace(s))
	if cleaned == "" {
		return fallback
	}
	return cleaned
}

// SendDispatchNotification 调用微信一次性订阅消息接口，向被派遣成员发送微信服务通知。
// 返回 sent=true 表示微信已受理下发（消耗 1 次提醒额度）；未配置或缺少 openid 时返回 (false, nil)。
func (w *weChatClient) SendDispatchNotification(ctx context.Context, msg DispatchNotifyPayload) (bool, error) {
	if !w.IsConfigured() || w.cfg.DispatchTemplateID == "" || msg.OpenID == "" {
		log.Printf("[wechat] skip dispatch notification: configured=%v template=%v has_openid=%v",
			w.IsConfigured(), w.cfg.DispatchTemplateID != "", msg.OpenID != "")
		return false, nil
	}

	token, err := w.getAccessToken(ctx)
	if err != nil {
		return false, err
	}

	payload := map[string]any{
		"touser":            msg.OpenID,
		"template_id":       w.cfg.DispatchTemplateID,
		"page":              msg.PagePath,
		"miniprogram_state": w.cfg.MiniProgramState,
		"lang":              "zh_CN",
		"data":              buildDispatchSubscribeData(msg),
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return false, err
	}

	endpoint := fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/message/subscribe/send?access_token=%s", url.QueryEscape(token))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return false, err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := w.httpClient.Do(req)
	if err != nil {
		return false, err
	}
	defer resp.Body.Close()

	var result subscribeResp
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return false, err
	}
	if result.ErrCode != 0 {
		return false, &WeChatAPIError{ErrCode: result.ErrCode, ErrMsg: result.ErrMsg}
	}
	return true, nil
}

func truncateRunes(s string, maxLen int) string {
	runes := []rune(s)
	if len(runes) <= maxLen {
		return s
	}
	if maxLen <= 3 {
		return string(runes[:maxLen])
	}
	return string(runes[:maxLen-1]) + "…"
}
