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

// 验证服务器地址
const VERIFY_URL = "http://v.qbaoju.eu.cc:18838/api/verify"

// 授权响应结构
type AuthResponse struct {
	Status string `json:"status"` // ok, expired, invalid
	Expire string `json:"expire"` // 2099-12-31
	Message string `json:"message"`
}

// 获取本机机器码 (简化版：使用 hostname + mac)
func GetMachineID() string {
	hostname, _ := os.Hostname()
	mac := "unknown"
	// 简单获取 MAC (Windows)
	out, err := exec.Command("getmac", "/nh", "/fo", "csv").Output()
	if err == nil {
		parts := strings.Split(string(out), ",")
		if len(parts) > 0 {
			mac = strings.TrimSpace(strings.ReplaceAll(parts[0], "\"", ""))
		}
	}
	return fmt.Sprintf("%s_%s", hostname, mac)
}

// 执行验证
func VerifyLicense() (*AuthResponse, error) {
	machineID := GetMachineID()
	
	// 构造请求
	reqURL := fmt.Sprintf("%s?machine_id=%s", VERIFY_URL, machineID)
	
	client := &http.Client{Timeout: 10 * time.Second}
	resp, err := client.Get(reqURL)
	if err != nil {
		return nil, fmt.Errorf("网络验证失败：%v", err)
	}
	defer resp.Body.Close()
	
	body, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, fmt.Errorf("读取响应失败：%v", err)
	}
	
	var result AuthResponse
	if err := json.Unmarshal(body, &result); err != nil {
		return nil, fmt.Errorf("解析响应失败：%v", err)
	}
	
	return &result, nil
}

// 检查本地缓存的授权状态 (简化版：仅检查文件是否存在及内容)
func CheckLocalCache() bool {
	// 实际应加密存储
	data, err := ioutil.ReadFile("fans_hi_auth.dat")
	if err != nil {
		return false
	}
	// 简单校验
	return len(data) > 0
}
