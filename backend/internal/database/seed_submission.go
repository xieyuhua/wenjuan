package database

import (
	"fmt"
	"log"
	"time"

	"formcenter/internal/model"
	"gorm.io/gorm"
)

func seedSubmissions(db *gorm.DB) error {
	if countOf(db, &model.FormSubmission{}) > 0 {
		return nil
	}
	var forms []model.Form
	if err := db.Order("id ASC").Find(&forms).Error; err != nil {
		return err
	}
	if len(forms) < 2 {
		return nil
	}

	type empInfo struct {
		ID       uint64
		Name     string
		No       string
		Mobile   string
		DeptL1   string
		DeptL2   string
		DeptL3   string
		DeptPath string
		DeptID   uint64
	}
	emps := []empInfo{
		{3, "张三", "E1001", "13800000001", "示例企业有限公司", "华东大区", "上海一部", "/1/3/5/", 5},
		{4, "李四", "E1002", "13800000002", "示例企业有限公司", "华东大区", "杭州分部", "/1/3/7/", 7},
		{5, "王五", "E1003", "13800000003", "示例企业有限公司", "华南大区", "广州分部", "/1/4/8/", 8},
	}

	stores := []struct {
		ID   uint64
		Name string
	}{
		{1, "上海南京东路店"}, {2, "上海徐家汇店"}, {4, "杭州西湖店"}, {6, "广州天河城店"},
	}

	now := time.Now()
	subs := make([]model.FormSubmission, 0, 8)
	for i := 0; i < 8; i++ {
		f := forms[i%2]
		emp := emps[i%len(emps)]
		st := stores[i%len(stores)]
		data := map[string]interface{}{}
		if f.Type == model.FormTypeVerify {
			data = map[string]interface{}{
				"store": st.Name, "material": []string{"宣传立牌", "试用装", "收银纸", "陈列架"}[i%4],
				"quantity": float64([]int{2, 5, 10, 1}[i%4]), "unit": []string{"件", "箱", "包", "套"}[i%4],
				"receiver": emp.Name, "receive_date": now.AddDate(0, 0, -i).Format("2006-01-02"),
				"remark": "门店活动现场使用",
			}
		} else {
			data = map[string]interface{}{
				"store": st.Name, "inspect_date": now.AddDate(0, 0, -i).Format("2006-01-02"),
				"inspector": emp.Name, "score": float64(3 + i%3),
				"issues": []string{"陈列不规范", "卫生不达标"},
				"detail": "入口陈列未按标准摆放，已现场提醒整改。",
			}
		}
		dataJSON, err := model.EncodeJSON(data)
		if err != nil {
			return err
		}
		verifyStatus := model.VerifyStatusNone
		status := model.SubmissionStatusSubmitted
		if f.Type == model.FormTypeVerify {
			verifyStatus = model.VerifyStatusPending
			if i%2 == 0 {
				verifyStatus = model.VerifyStatusPassed
				status = model.SubmissionStatusVerified
			}
		}
		sub := model.FormSubmission{
			FormID: f.ID, FormTitle: f.Title, FormType: f.Type,
			EmployeeID: emp.ID, EmployeeName: emp.Name, EmployeeNo: emp.No, Mobile: emp.Mobile,
			DeptID: emp.DeptID, DeptPath: emp.DeptPath,
			DeptNames: emp.DeptL1 + "/" + emp.DeptL2 + "/" + emp.DeptL3, DeptLevel: 3,
			DeptL1: emp.DeptL1, DeptL2: emp.DeptL2, DeptL3: emp.DeptL3,
			StoreID: st.ID, StoreName: st.Name,
			Data: dataJSON, Status: status, VerifyStatus: verifyStatus,
			Source: "wecom", CreatedAt: now.AddDate(0, 0, -i).Add(time.Duration(i) * time.Hour),
		}
		if verifyStatus == model.VerifyStatusPassed {
			t := now.AddDate(0, 0, -i).Add(3 * time.Hour)
			sub.VerifyAt = &t
			sub.VerifyByID = 1
			sub.VerifyByName = "系统管理员"
			sub.VerifyRemark = "已核对物料出库单"
			sub.VerifyCode = fmt.Sprintf("HX%s%04d", t.Format("060102"), 1000+i)
		} else if f.Type == model.FormTypeVerify {
			sub.VerifyCode = fmt.Sprintf("HX%s%04d", now.Format("060102"), 2000+i)
		}
		subs = append(subs, sub)
	}
	// 追加 2 条同部门待核销记录（张三 / 孙七），便于演示核销台与「同事代核销」
	var verifyForm *model.Form
	for i := range forms {
		if forms[i].Type == model.FormTypeVerify {
			verifyForm = &forms[i]
			break
		}
	}
	if verifyForm != nil {
		extras := []struct {
			emp      empInfo
			material string
			qty      int
			day      int
		}{
			{empInfo{3, "张三", "E1001", "13800000001", "示例企业有限公司", "华东大区", "上海一部", "/1/3/5/", 5}, "宣传立牌", 6, 1},
			{empInfo{7, "孙七", "E1005", "13800000005", "示例企业有限公司", "华东大区", "上海一部", "/1/3/5/", 5}, "试用装", 12, 2},
		}
		for k, ex := range extras {
			data, err := model.EncodeJSON(map[string]interface{}{
				"store": "上海南京东路店", "material": ex.material, "quantity": float64(ex.qty),
				"unit": "件", "receiver": ex.emp.Name,
				"receive_date": now.AddDate(0, 0, -ex.day).Format("2006-01-02"),
				"remark":       "演示待核销记录",
			})
			if err != nil {
				return err
			}
			subs = append(subs, model.FormSubmission{
				FormID: verifyForm.ID, FormTitle: verifyForm.Title, FormType: verifyForm.Type,
				EmployeeID: ex.emp.ID, EmployeeName: ex.emp.Name, EmployeeNo: ex.emp.No, Mobile: ex.emp.Mobile,
				DeptID: ex.emp.DeptID, DeptPath: ex.emp.DeptPath,
				DeptNames: ex.emp.DeptL1 + "/" + ex.emp.DeptL2 + "/" + ex.emp.DeptL3, DeptLevel: 3,
				DeptL1: ex.emp.DeptL1, DeptL2: ex.emp.DeptL2, DeptL3: ex.emp.DeptL3,
				StoreID: 1, StoreName: "上海南京东路店",
				Data: data, Status: model.SubmissionStatusSubmitted, VerifyStatus: model.VerifyStatusPending,
				VerifyCode: fmt.Sprintf("HX%s%04d", now.Format("060102"), 3000+k),
				Source:     "wecom",
				CreatedAt:  now.AddDate(0, 0, -ex.day).Add(time.Duration(k) * time.Minute),
			})
		}
		// 追加 1 条已作废记录，便于演示「作废」的标识与留痕
		if data, err := model.EncodeJSON(map[string]interface{}{
			"store": "上海南京东路店", "material": "宣传立牌", "quantity": float64(3),
			"unit": "件", "receiver": "张三",
			"receive_date": now.AddDate(0, 0, -3).Format("2006-01-02"),
			"remark":       "重复登记",
		}); err == nil {
			cancelAt := now.AddDate(0, 0, -3).Add(90 * time.Minute)
			subs = append(subs, model.FormSubmission{
				FormID: verifyForm.ID, FormTitle: verifyForm.Title, FormType: verifyForm.Type,
				EmployeeID: 3, EmployeeName: "张三", EmployeeNo: "E1001", Mobile: "13800000001",
				DeptID: 5, DeptPath: "/1/3/5/",
				DeptNames: "示例企业有限公司/华东大区/上海一部", DeptLevel: 3,
				DeptL1: "示例企业有限公司", DeptL2: "华东大区", DeptL3: "上海一部",
				StoreID: 1, StoreName: "上海南京东路店",
				Data: data, Status: model.SubmissionStatusCanceled, VerifyStatus: model.VerifyStatusPending,
				VerifyCode:   fmt.Sprintf("HX%s%04d", now.Format("060102"), 3990),
				Source:       "wecom",
				CreatedAt:    now.AddDate(0, 0, -3),
				CancelAt:     &cancelAt,
				CancelByID:   1,
				CancelByName: "系统管理员",
				CancelReason: "重复登记，作废后重新提交",
			})
		}
	}

	if err := db.Create(&subs).Error; err != nil {
		return fmt.Errorf("初始化提交记录失败: %w", err)
	}
	log.Printf("[seed] 已写入演示数据：%d 个部门 / %d 名员工 / %d 家门店 / %d 个表单 / %d 条记录", 10, 7, 9, len(forms), len(subs))
	return nil
}

func floatPtr(f float64) *float64 { return &f }
