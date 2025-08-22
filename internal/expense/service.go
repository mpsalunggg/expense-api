package expense

type Service interface {
	GetAll() ([]Expense, error)
	GetByID(id uint) (Expense, error)
	Create(in Expense) (Expense, error)
	Update(id uint, in Expense) (Expense, error)
	Delete(id uint) error
}

type service struct{ repo Repository }

func NewService(repo Repository) Service {
	return &service{repo}
}

func (s *service) GetAll() ([]Expense, error) { 
	return s.repo.GetAll() 
}

func (s *service) GetByID(id uint) (Expense, error) { 
	return s.repo.GetByID(id) 
}

func (s *service) Create(in Expense) (Expense, error) {
	return s.repo.Create(in)
}

func (s *service) Update(id uint, in Expense) (Expense, error) {
	in.ID = id
	return s.repo.Update(in)
}

func (s *service) Delete(id uint) error { 
	return s.repo.Delete(id) 
}
