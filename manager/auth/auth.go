package auth

import (
	"encoding/json"
	"fmt"
	"io/ioutil"
	"net/http"
	"os"
	"os/exec"
	"strings"
	"time"
)

const VERIFY_URL = "http://36.137.210.159:18838/api/verify"
const CUSTOMER_QQ = "48403922"

type AuthResponse struct {
	Status  string `json:"status"`
	Expire  string `json:"expire"`
	Message string `json:"message"`
}

// 获取机器码 (主机名 + 第二块网卡MAC)
func GetMachineID() (string, error) {
	h, _ := os.Hostname()
	m := "unknown"
	out, err := exec.Command("getmac", "/nh", "/fo", "csv").Output()
	if err == nil {
		parts := strings.Split(string(out), ",")
		if len(parts) >= 2 {
			m = strings.TrimSpace(strings.ReplaceAll(parts[1], "\"", ""))
		}
	}
	return fmt.Sprintf("%s_%s", h, m), nil
}

// 请求验证服务器
func VerifyLicense(machineID string) (*AuthResponse, error) {
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(VERIFY_URL + "?machine_id=" + machineID)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	var r AuthResponse
	json.Unmarshal(body, &r)
	return &r, nil
}

// Windows 弹窗 + 复制机器码到剪贴板
func ShowAuthDialog(machineID string) {
	// 复制到剪贴板
	exec.Command("cmd", "/c", "echo", machineID, "|", "clip").Run()

	// 调用 PowerShell 弹窗
	msg := fmt.Sprintf("授权验证失败！\n\n您的机器码:\n%s\n\n(已自动复制到剪贴板)\n请联系客服开通\nQQ: %s", machineID, CUSTOMER_QQ)
	exec.Command("powershell", "-Command", 
		fmt.Sprintf(`Add-Type -AssemblyName System.Windows.Forms; [System.Windows.Forms.MessageBox]\::Show('%s', 'Fans-Hi 授权提示')`, msg)).Run()
}
