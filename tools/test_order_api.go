package main

import (
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"time"
)

func main() {
	fmt.Println("=== 测试订单查询API ===")

	// 1. 先注册用户
	registerData := map[string]interface{}{
		"username": "testuser",
		"password": "123456",
		"phone":    "13800138000",
		"email":    "test@example.com",
		"realName": "测试用户",
		"idCard":   "110101199001011234",
	}

	fmt.Println("1. 注册用户...")
	registerResp, err := makeRequest("POST", "http://localhost:8080/api/user/register", registerData)
	if err != nil {
		fmt.Printf("注册失败: %v\n", err)
		return
	}
	fmt.Printf("注册响应: %s\n", registerResp)

	// 2. 登录获取token
	loginData := map[string]interface{}{
		"username": "testuser",
		"password": "123456",
	}

	fmt.Println("\n2. 用户登录...")
	loginResp, err := makeRequest("POST", "http://localhost:8080/api/user/login", loginData)
	if err != nil {
		fmt.Printf("登录失败: %v\n", err)
		return
	}
	fmt.Printf("登录响应: %s\n", loginResp)

	// 解析登录响应获取token
	var loginResult map[string]interface{}
	if err := json.Unmarshal([]byte(loginResp), &loginResult); err != nil {
		fmt.Printf("解析登录响应失败: %v\n", err)
		return
	}

	token, ok := loginResult["data"].(map[string]interface{})["token"].(string)
	if !ok {
		fmt.Println("获取token失败")
		return
	}
	if len(token) > 20 {
		fmt.Printf("获取到token: %s\n", token[:20]+"...")
	} else {
		fmt.Printf("获取到token: %s\n", token)
	}

	// 3. 查询订单列表
	fmt.Println("\n3. 查询订单列表...")
	orderResp, err := makeAuthenticatedRequest("GET", "http://localhost:8080/api/ticket/orders", nil, token)
	if err != nil {
		fmt.Printf("查询订单失败: %v\n", err)
		return
	}
	fmt.Printf("订单查询响应: %s\n", orderResp)

	// 4. 测试公共车票查询接口
	fmt.Println("\n4. 测试公共车票查询...")
	ticketQuery := map[string]interface{}{
		"fromStation": "1",
		"toStation":   "2",
		"travelDate":  time.Now().Format("2006-01-02"),
	}

	ticketResp, err := makeRequest("POST", "http://localhost:8080/api/tickets", ticketQuery)
	if err != nil {
		fmt.Printf("车票查询失败: %v\n", err)
		return
	}
	fmt.Printf("车票查询响应: %s\n", ticketResp)
}

func makeRequest(method, url string, data interface{}) (string, error) {
	var reqBody io.Reader

	if data != nil {
		jsonData, err := json.Marshal(data)
		if err != nil {
			return "", err
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}

func makeAuthenticatedRequest(method, url string, data interface{}, token string) (string, error) {
	var reqBody io.Reader

	if data != nil {
		jsonData, err := json.Marshal(data)
		if err != nil {
			return "", err
		}
		reqBody = bytes.NewBuffer(jsonData)
	}

	req, err := http.NewRequest(method, url, reqBody)
	if err != nil {
		return "", err
	}

	req.Header.Set("Content-Type", "application/json")
	req.Header.Set("Authorization", "Bearer "+token)

	client := &http.Client{}
	resp, err := client.Do(req)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}

	return string(body), nil
}
