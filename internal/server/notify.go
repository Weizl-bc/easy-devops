package server

import (
	"bytes"
	"crypto/hmac"
	"crypto/sha256"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"net/url"
	"strconv"
	"strings"
	"time"

	"github.com/Weizl-bc/easy-devops/internal/crypto"
	"github.com/Weizl-bc/easy-devops/internal/model"
	"github.com/Weizl-bc/easy-devops/internal/store"
)

type Notifier struct {
	store  *store.Store
	client *http.Client
}

func NewNotifier(st *store.Store) *Notifier {
	return &Notifier{
		store: st,
		client: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (n *Notifier) NotifyExecution(channelIDs []string, execRec *model.Execution) {
	title := fmt.Sprintf("[Easy-DevOps] %s - %s", execRec.JobName, statusLabelZH(execRec.Status))
	var nodeLines []string
	for _, ne := range execRec.NodeExecutions {
		nodeLines = append(nodeLines, fmt.Sprintf("- %s (%s): %s (exit=%d, %dms)", ne.NodeName, ne.OSType, statusLabelZH(ne.Status), ne.ExitCode, ne.DurationMs))
	}
	summary := fmt.Sprintf("任务：%s\n状态：%s\n触发：%s (%s)\n节点：成功 %d / 失败 %d / 总计 %d\n耗时：%dms\nID：%s",
		execRec.JobName, statusLabelZH(execRec.Status), execRec.TriggerType, execRec.TriggerSource,
		execRec.SuccessNodes, execRec.FailedNodes, execRec.TotalNodes, execRec.DurationMs, execRec.ID)
	if len(nodeLines) > 0 {
		summary += "\n\n节点明细：\n" + strings.Join(nodeLines, "\n")
	}

	rawPayload := map[string]any{
		"event":         "execution_finished",
		"execution_id":  execRec.ID,
		"job_id":        execRec.JobID,
		"job_name":      execRec.JobName,
		"status":        execRec.Status,
		"trigger_type":  execRec.TriggerType,
		"duration_ms":   execRec.DurationMs,
		"total_nodes":   execRec.TotalNodes,
		"success_nodes": execRec.SuccessNodes,
		"failed_nodes":  execRec.FailedNodes,
		"nodes":         execRec.NodeExecutions,
	}

	for _, id := range channelIDs {
		ch, err := n.store.GetNotificationChannel(id)
		if err != nil || !ch.Enabled {
			continue
		}
		if err := n.Send(ch, title, summary, rawPayload); err != nil {
			log.Printf("[notify] channel %s (%s) failed: %v", ch.Name, ch.Type, err)
		}
	}
}

func (n *Notifier) SendTest(ch *model.NotificationChannel) error {
	title := "[Easy-DevOps] 通知渠道测试"
	text := fmt.Sprintf("这是一条来自 Easy-DevOps 的测试消息。\n渠道：%s (%s)\n时间：%s",
		ch.Name, ch.Type, time.Now().Format("2006-01-02 15:04:05"))
	raw := map[string]any{
		"event":   "test",
		"channel": ch.Name,
		"time":    time.Now().UTC().Format(time.RFC3339),
	}
	return n.Send(ch, title, text, raw)
}

func (n *Notifier) Send(ch *model.NotificationChannel, title, text string, rawPayload map[string]any) error {
	targetURL := ch.URL
	var bodyBytes []byte
	var err error
	headers := map[string]string{"Content-Type": "application/json"}

	switch ch.Type {
	case model.NotifyDingTalk:
		if ch.Secret != "" {
			ts := strconv.FormatInt(time.Now().UnixMilli(), 10)
			sign := hmacBase64(ch.Secret, ts+"\n"+ch.Secret)
			targetURL = appendQuery(targetURL, "timestamp", ts)
			targetURL = appendQuery(targetURL, "sign", sign)
		}
		md := fmt.Sprintf("### %s\n\n%s", title, strings.ReplaceAll(text, "\n", "\n\n"))
		bodyBytes, err = json.Marshal(map[string]any{
			"msgtype": "markdown",
			"markdown": map[string]string{
				"title": title,
				"text":  md,
			},
		})
	case model.NotifyFeishu:
		payload := map[string]any{
			"msg_type": "text",
			"content": map[string]string{
				"text": title + "\n" + text,
			},
		}
		if ch.Secret != "" {
			ts := strconv.FormatInt(time.Now().Unix(), 10)
			payload["timestamp"] = ts
			payload["sign"] = hmacBase64(ts+"\n"+ch.Secret, "")
		}
		bodyBytes, err = json.Marshal(payload)
	case model.NotifyWeCom:
		md := fmt.Sprintf("**%s**\n%s", title, text)
		bodyBytes, err = json.Marshal(map[string]any{
			"msgtype": "markdown",
			"markdown": map[string]string{
				"content": md,
			},
		})
	default: // webhook
		bodyBytes, err = json.Marshal(rawPayload)
		if err == nil && ch.Secret != "" {
			headers["X-Signature-256"] = "sha256=" + crypto.ComputeHMACSHA256Hex(ch.Secret, bodyBytes)
		}
	}
	if err != nil {
		return err
	}

	req, err := http.NewRequest(http.MethodPost, targetURL, bytes.NewReader(bodyBytes))
	if err != nil {
		return err
	}
	for k, v := range headers {
		req.Header.Set(k, v)
	}
	resp, err := n.client.Do(req)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return fmt.Errorf("webhook returned HTTP %d", resp.StatusCode)
	}
	return nil
}

func hmacBase64(key, msg string) string {
	mac := hmac.New(sha256.New, []byte(key))
	if msg != "" {
		mac.Write([]byte(msg))
	}
	return base64.StdEncoding.EncodeToString(mac.Sum(nil))
}

func appendQuery(rawURL, key, val string) string {
	u, err := url.Parse(rawURL)
	if err != nil {
		return rawURL
	}
	q := u.Query()
	q.Set(key, val)
	u.RawQuery = q.Encode()
	return u.String()
}

func statusLabelZH(st string) string {
	switch st {
	case model.StatusPending:
		return "等待中"
	case model.StatusRunning:
		return "执行中"
	case model.StatusSuccess:
		return "成功"
	case model.StatusPartialFailed:
		return "部分失败"
	case model.StatusFailed:
		return "失败"
	case model.StatusCancelled:
		return "已取消"
	case model.StatusTimeout:
		return "超时"
	case model.StatusInterrupted:
		return "已中断"
	case model.StatusSkipped:
		return "已跳过"
	default:
		return st
	}
}
