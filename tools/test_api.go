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
	fmt.Println("🚀 开始测试12306系统API接口...")

	// 测试健康检查
	fmt.Println("\n1. 测试健康检查接口:")
	testHealthCheck()

	// 测试登录接口
	fmt.Println("\n2. 测试登录接口:")
	testLogin()

	// 测试车站接口
	fmt.Println("\n3. 测试车站接口:")
	testStations()

	fmt.Println("\n✅ 所有测试完成!")
}

func testHealthCheck() {
	resp, err := http.Get("http://localhost:8080/health")
	if err != nil {
		fmt.Printf("❌ 健康检查失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("状态码: %d\n", resp.StatusCode)
	fmt.Printf("响应内容: %s\n", string(body))
}

func testLogin() {
	// 准备登录数据
	loginData := map[string]string{
		"username": "testuser",
		"password": "123456",
	}

	jsonData, _ := json.Marshal(loginData)

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("POST", "http://localhost:8080/api/user/login", bytes.NewBuffer(jsonData))
	if err != nil {
		fmt.Printf("❌ 创建请求失败: %v\n", err)
		return
	}

	req.Header.Set("Content-Type", "application/json")

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("❌ 发送请求失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("状态码: %d\n", resp.StatusCode)
	fmt.Printf("响应内容: %s\n", string(body))

	// 解析响应获取token
	var result map[string]interface{}
	if err := json.Unmarshal(body, &result); err == nil {
		if data, ok := result["data"].(map[string]interface{}); ok {
			if token, ok := data["token"].(string); ok {
				// 确保token长度足够
				tokenDisplay := token
				if len(token) > 20 {
					tokenDisplay = token[:20]
				}
				fmt.Printf("✅ 成功获取token: %s...\n", tokenDisplay)

				// 测试需要认证的接口
				testProtectedAPI(token)
			}
		}
	}
}

func testStations() {
	resp, err := http.Get("http://localhost:8080/api/base/stations")
	if err != nil {
		fmt.Printf("❌ 获取车站数据失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("状态码: %d\n", resp.StatusCode)
	fmt.Printf("响应内容: %s\n", string(body))
}

func testProtectedAPI(token string) {
	fmt.Println("\n4. 测试需要认证的接口:")

	client := &http.Client{Timeout: 10 * time.Second}
	req, err := http.NewRequest("GET", "http://localhost:8080/api/user/info", nil)
	if err != nil {
		fmt.Printf("❌ 创建认证请求失败: %v\n", err)
		return
	}

	req.Header.Set("Authorization", "Bearer "+token)

	resp, err := client.Do(req)
	if err != nil {
		fmt.Printf("❌ 发送认证请求失败: %v\n", err)
		return
	}
	defer resp.Body.Close()

	body, _ := io.ReadAll(resp.Body)
	fmt.Printf("状态码: %d\n", resp.StatusCode)
	fmt.Printf("响应内容: %s\n", string(body))
}
