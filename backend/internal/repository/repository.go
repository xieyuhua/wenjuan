package repository

import (
	"errors"

	"gorm.io/gorm"
)

// ErrNotFound 统一未找到错误，service 层据此转为业务错误。
var ErrNotFound = gorm.ErrRecordNotFound

type Repos struct {
	Employee   *EmployeeRepo
	Dept       *DeptRepo
	Store      *StoreRepo
	Form       *FormRepo
	Submission *SubmissionRepo
	Setting    *SettingRepo
	Log        *LogRepo
	Attachment *AttachmentRepo
	Workbench  *WorkbenchRepo
	Plugin     *PluginRepo
	Booking    *BookingRepo
}

func New(db *gorm.DB) *Repos {
	return &Repos{
		Employee:   &EmployeeRepo{db: db},
		Dept:       &DeptRepo{db: db},
		Store:      &StoreRepo{db: db},
		Form:       &FormRepo{db: db},
		Submission: &SubmissionRepo{db: db},
		Setting:    &SettingRepo{db: db},
		Log:        &LogRepo{db: db},
		Attachment: &AttachmentRepo{db: db},
		Workbench:  &WorkbenchRepo{db: db},
		Plugin:     &PluginRepo{db: db},
		Booking:    &BookingRepo{db: db},
	}
}

// IsNotFound 判断是否记录不存在。
func IsNotFound(err error) bool {
	return errors.Is(err, gorm.ErrRecordNotFound)
}
