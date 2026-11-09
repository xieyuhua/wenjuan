// 命令行工具：查看账号列表、重置账号密码（忘记管理员密码时使用）
//
// 用法（在 backend 目录下执行）：
//
//	go run ./cmd/passwd -list                        # 列出所有账号
//	go run ./cmd/passwd -u admin -p 新密码            # 重置 admin 的密码
//	go run ./cmd/passwd -u admin                     # 不写 -p 时重置为 123456
//
// 生产环境请先停止服务（sqlite 单写）或用 mysql 直接执行。
package main

import (
	"flag"
	"fmt"
	"os"
	"strings"

	"formcenter/internal/config"
	"formcenter/internal/database"
	"formcenter/internal/model"
	"formcenter/internal/service"
)

func main() {
	cfgPath := flag.String("c", "configs/config.yaml", "配置文件路径")
	username := flag.String("u", "", "账号（用户名或工号）")
	password := flag.String("p", "123456", "新密码，至少 6 位")
	list := flag.Bool("list", false, "列出全部账号")
	flag.Parse()

	cfg, err := config.Load(*cfgPath)
	if err != nil {
		exitf("加载配置失败: %v", err)
	}
	db, err := database.Open(cfg)
	if err != nil {
		exitf("连接数据库失败: %v", err)
	}

	if *list {
		var emps []model.Employee
		if err := db.Order("id asc").Find(&emps).Error; err != nil {
			exitf("查询账号失败: %v", err)
		}
		fmt.Printf("共 %d 个账号（数据库: %s）\n", len(emps), cfg.Database.Driver)
		fmt.Printf("%-4s %-18s %-10s %-10s %-12s %-8s %s\n", "ID", "账号", "工号", "姓名", "手机号", "角色", "状态")
		for _, e := range emps {
			status := "停用"
			if e.Status == 1 {
				status = "在职"
			}
			wecom := ""
			if e.WeComUserID != nil && *e.WeComUserID != "" {
				wecom = "企微:" + *e.WeComUserID
			}
			fmt.Printf("%-4d %-18s %-10s %-10s %-12s %-8s %s %s\n",
				e.ID, e.Username, dash(e.EmployeeNo), dash(e.Name), dash(e.Mobile), e.Role, status, wecom)
		}
		return
	}

	if strings.TrimSpace(*username) == "" {
		exitf("请用 -u 指定账号（可先执行 go run ./cmd/passwd -list 查看）")
	}
	if len(*password) < 6 {
		exitf("新密码至少 6 位")
	}

	var emp model.Employee
	q := db.Where("username = ? OR employee_no = ?", *username, *username).Limit(1).Find(&emp)
	if q.Error != nil {
		exitf("查询账号失败: %v", q.Error)
	}
	if emp.ID == 0 {
		exitf("账号 %s 不存在，可执行 go run ./cmd/passwd -list 查看全部账号", *username)
	}

	hash, err := service.HashPassword(*password)
	if err != nil {
		exitf("生成密码摘要失败: %v", err)
	}
	if err := db.Model(&model.Employee{}).Where("id = ?", emp.ID).
		Update("password_hash", hash).Error; err != nil {
		exitf("写入新密码失败: %v", err)
	}

	fmt.Printf("已重置：%s（%s，%s）→ 新密码 %s\n", emp.Username, dash(emp.Name), emp.Role, *password)
	fmt.Println("提示：如果服务正在运行，请重启服务后（或直接）用新密码登录；已登录的旧会话仍然有效。")
}

func dash(s string) string {
	if strings.TrimSpace(s) == "" {
		return "-"
	}
	return s
}

func exitf(format string, args ...interface{}) {
	fmt.Fprintf(os.Stderr, format+"\n", args...)
	os.Exit(1)
}
