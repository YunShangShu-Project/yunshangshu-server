package service

import (
	"bytes"
	"context"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"sync"
	"time"

	"yunshanghua/internal/config"
)

type WeChatClient interface {
	IsConfigured() bool
	Code2Session(ctx context.Context, code string) (string, error)
	SendDispatchNotification(ctx context.Context, msg DispatchNotifyPayload) error
}

type DispatchNotifyPayload struct {
	OpenID         string
	TaskDate       string
	Content        string
	DispatcherName string
	PriorityLabel  string
	PagePath       string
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

// SendDispatchNotification 调用微信一次性订阅消息接口，向被派遣成员发送微信服务通知。
func (w *weChatClient) SendDispatchNotification(ctx context.Context, msg DispatchNotifyPayload) error {
	if !w.IsConfigured() || w.cfg.DispatchTemplateID == "" || msg.OpenID == "" {
		log.Printf("[wechat] skip dispatch notification: configured=%v template=%v has_openid=%v",
			w.IsConfigured(), w.cfg.DispatchTemplateID != "", msg.OpenID != "")
		return nil
	}

	token, err := w.getAccessToken(ctx)
	if err != nil {
		return err
	}

	payload := map[string]any{
		"touser":            msg.OpenID,
		"template_id":       w.cfg.DispatchTemplateID,
		"page":              msg.PagePath,
		"miniprogram_state": w.cfg.MiniProgramState,
		"lang":              "zh_CN",
		"data": map[string]map[string]string{
			"thing1": {"value": truncateRunes(msg.Content, 20)},
			"thing2": {"value": truncateRunes(msg.DispatcherName, 20)},
			"date3":  {"value": msg.TaskDate},
			"thing4": {"value": truncateRunes(msg.PriorityLabel, 20)},
		},
	}

	bodyBytes, err := json.Marshal(payload)
	if err != nil {
		return err
	}

	endpoint := fmt.Sprintf("https://api.weixin.qq.com/cgi-bin/message/subscribe/send?access_token=%s", url.QueryEscape(token))
	req, err := http.NewRequestWithContext(ctx, http.MethodPost, endpoint, bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}
	req.Header.Set("Content-Type", "application/json")

	resp, err := w.httpClient.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	var result subscribeResp
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return err
	}
	if result.ErrCode != 0 {
		return fmt.Errorf("wechat subscribe send error %d: %s", result.ErrCode, result.ErrMsg)
	}
	return nil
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
