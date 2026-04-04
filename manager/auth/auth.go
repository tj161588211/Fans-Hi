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

func GetMachineID() string {
	hostname, _ := os.Hostname()
	mac := "unknown"
	out, err := exec.Command("getmac", "/nh", "/fo", "csv").Output()
	if err == nil {
		parts := strings.Split(string(out), ",")
		if len(parts) > 0 {
			mac = strings.TrimSpace(strings.ReplaceAll(parts[0], "\"", ""))
		}
	}
	return fmt.Sprintf("%s_%s", hostname, mac)
}

func ShowAuthDialog(machineID string) {
	// 复制到剪贴板
	cmd := exec.Command("cmd", "/c", "echo", machineID, "|", "clip")
	cmd.Run()
	
	// 显示消息（Windows消息框）
	msg := fmt.Sprintf("授权失败！\n\n机器码: %s\n已复制到剪贴板\n\n客服QQ: %s", machineID, CUSTOMER_QQ)
	exec.Command("cmd", "/c", "msg", "*", "/TIME:0", msg).Start()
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
