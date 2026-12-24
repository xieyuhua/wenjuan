package service

import (
	"strings"

	"formcenter/internal/dto"
	"formcenter/internal/model"
	"formcenter/internal/pkg/apperr"
	"formcenter/internal/repository"
)

// StoreService 门店维护 + 下拉搜索
type StoreService struct {
	repos *repository.Repos
	org   *OrgService
}

func NewStoreService(repos *repository.Repos, org *OrgService) *StoreService {
	return &StoreService{repos: repos, org: org}
}

// Search 门店下拉搜索（供表单填写时的远程搜索）。
func (s *StoreService) Search(keyword string, limit int) ([]model.Store, error) {
	list, err := s.repos.Store.Search(keyword, limit)
	if err != nil {
		return nil, err
	}
	if list == nil {
		list = []model.Store{}
	}
	return list, nil
}

// List 门店列表（后台维护）。
func (s *StoreService) List(q dto.StoreQuery) ([]model.Store, int64, error) {
	q.Normalize()
	f := repository.StoreFilter{
		Keyword: q.Keyword, Region: q.Region, AreaCode: q.AreaCode,
		Status: q.Status, DeptID: q.DeptID,
		Page: q.Page, PageSize: q.PageSize,
	}
	list, total, err := s.repos.Store.List(f)
	if list == nil {
		list = []model.Store{}
	}
	return list, total, err
}

func (s *StoreService) Regions() ([]string, error) {
	list, err := s.repos.Store.Regions()
	if list == nil {
		list = []string{}
	}
	return list, err
}

func (s *StoreService) Detail(id uint64) (*model.Store, error) {
	st, err := s.repos.Store.FindByID(id)
	if err != nil {
		return nil, apperr.NotFound("门店不存在")
	}
	return st, nil
}

func (s *StoreService) Create(req dto.StoreUpsertReq) (*model.Store, error) {
	code := strings.TrimSpace(req.Code)
	ent := strings.TrimSpace(req.EnterpriseCode)
	if _, err := s.repos.Store.FindByEnterpriseCode(ent, code); err == nil {
		return nil, apperr.Conflict("门店编码 %s 已存在", code)
	}
	st := &model.Store{
		Code: code, EnterpriseCode: ent, AreaCode: req.AreaCode,
		Name: strings.TrimSpace(req.Name), ShortName: req.ShortName,
		Region: req.Region, Province: req.Province, City: req.City, District: req.District,
		Address: req.Address, Manager: req.Manager, ManagerMobile: req.ManagerMobile,
		Phone:  req.Phone,
		DeptID: req.DeptID, Status: req.Status, Sort: req.Sort, Remark: req.Remark,
	}
	if st.Status != model.StatusDisabled {
		st.Status = model.StatusEnabled
	}
	s.resolveDept(st)
	if err := s.repos.Store.Create(st); err != nil {
		return nil, err
	}
	return st, nil
}

func (s *StoreService) Update(id uint64, req dto.StoreUpsertReq) (*model.Store, error) {
	st, err := s.repos.Store.FindByID(id)
	if err != nil {
		return nil, apperr.NotFound("门店不存在")
	}
	code := strings.TrimSpace(req.Code)
	ent := strings.TrimSpace(req.EnterpriseCode)
	if exist, err := s.repos.Store.FindByEnterpriseCode(ent, code); err == nil && exist.ID != id {
		return nil, apperr.Conflict("门店编码 %s 已被其他门店占用", code)
	}
	oldCode := st.Code
	st.Code = code
	st.EnterpriseCode = ent
	st.AreaCode = req.AreaCode
	st.Name = strings.TrimSpace(req.Name)
	st.ShortName = req.ShortName
	st.Region = req.Region
	st.Province = req.Province
	st.City = req.City
	st.District = req.District
	st.Address = req.Address
	st.Manager = req.Manager
	st.ManagerMobile = req.ManagerMobile
	st.Phone = req.Phone
	st.DeptID = req.DeptID
	st.Status = req.Status
	if st.Status != model.StatusDisabled {
		st.Status = model.StatusEnabled
	}
	st.Sort = req.Sort
	st.Remark = req.Remark
	s.resolveDept(st)
	if err := s.repos.Store.Save(st); err != nil {
		return nil, err
	}
	// 门店编码变更时，同步员工的门店编码/名称快照，避免导入核查/导出出现「门店编码不存在」的断链
	if oldCode != "" && oldCode != st.Code {
		_ = s.repos.Employee.DB().Model(&model.Employee{}).
			Where("store_id = ?", st.ID).
			Updates(map[string]interface{}{"store_code": st.Code, "store_name": st.Name}).Error
	}
	return st, nil
}

// Members 门店人员（按 store_id 关联；导入时由门店编码建立关联）。
func (s *StoreService) Members(storeID uint64) ([]model.Employee, int64, error) {
	f := repository.EmployeeFilter{StoreID: storeID, Page: 1, PageSize: 200}
	list, total, err := s.repos.Employee.List(f)
	if list == nil {
		list = []model.Employee{}
	}
	return list, total, err
}

func (s *StoreService) Delete(id uint64) error {
	if _, err := s.repos.Store.FindByID(id); err != nil {
		return apperr.NotFound("门店不存在")
	}
	return s.repos.Store.Delete(id)
}

func (s *StoreService) fillDeptName(st *model.Store) {
	if st.DeptID == 0 {
		st.DeptName = ""
		return
	}
	if snap := s.org.SnapshotOf(st.DeptID); snap.Name != "" {
		st.DeptName = snap.Name
	}
}

// resolveDept 未手选部门时，按「企业编码 + 区域编码」自动关联组织架构（导入与本页保存共用同一规则）。
func (s *StoreService) resolveDept(st *model.Store) {
	if st.DeptID == 0 && st.AreaCode != "" {
		if d, err := s.repos.Dept.FindByEnterpriseCode(st.EnterpriseCode, st.AreaCode); err == nil {
			st.DeptID = d.ID
		}
	}
	s.fillDeptName(st)
}
