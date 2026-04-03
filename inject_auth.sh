#!/bin/bash
FILE="main.go"
TMP=$(mktemp)
FOUND=0

while IFS= read -r line; do
    echo "$line" >> "$TMP"
    if [[ $FOUND -eq 0 ]] && [[ "$line" =~ "func main\(\) {" ]]; then
        # 找到 main 函数，下一行插入验证代码
        cat >> "$TMP" << 'CODE'
	// Fans-Hi v1.0.1 License Check
	fmt.Println("🛡️ 正在验证 Fans-Hi 授权...")
	resp, err := auth.VerifyLicense()
	if err != nil || resp.Status != "ok" {
		fatalf("❌ 授权验证失败：%v\n请联系管理员获取授权。错误详情：%v", resp, err)
	}
	fmt.Printf("✅ 授权成功！有效期至：%s\n", resp.Expire)
CODE
        FOUND=1
    fi
done < "$FILE"

mv "$TMP" "$FILE"
