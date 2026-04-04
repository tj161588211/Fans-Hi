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

const (
	VERIFY_URL  = "http://36.137.210.159:18838/api/verify"
	CUSTOMER_QQ = "48403922"
)

type AuthResponse struct {
	Status  string `json:"status"`
	Expire  string `json:"expire"`
	Message string `json:"message"`
}

func GetMachineID() string {
	hostname, _ := os.Hostname()
	mac := "unknown"
	out, err := exec.Command("getmac", "/nh", "/fo", "csv").Output()
	if err == nil {
		lines := strings.Split(string(out), "\n")
		for _, line := range lines {
			parts := strings.Split(line, ",")
			if len(parts) >= 2 {
				m := strings.TrimSpace(strings.ReplaceAll(parts[1], "\"", ""))
				if m != "" && m != "N/A" {
					mac = m
					break
				}
			}
		}
	}
	return fmt.Sprintf("%s_%s", hostname, mac)
}

func ShowAuthDialog(machineID string) {
	msg := fmt.Sprintf("授权未通过！\n\n您的机器码：\n%s\n\n已自动复制，请联系客服开通\nQQ: %s", machineID, CUSTOMER_QQ)
	// Windows 弹窗
	exec.Command("powershell", "-Command",
		fmt.Sprintf(`[System.Windows.Forms.MessageBox]::Show('%s', 'Fans-Hi 授权提示')`, msg)).Run()
	// 复制到剪贴板
	exec.Command("powershell", "-Command",
		fmt.Sprintf(`Set-Clipboard -Value '%s'`, machineID)).Run()
}

func VerifyLicense(machineID string) (*AuthResponse, error) {
	reqURL := fmt.Sprintf("%s?machine_id=%s", VERIFY_URL, machineID)
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(reqURL)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	body, _ := ioutil.ReadAll(resp.Body)
	var result AuthResponse
	json.Unmarshal(body, &result)
	return &result, nil
}
