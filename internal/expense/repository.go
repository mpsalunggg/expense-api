package expense

import "gorm.io/gorm"

type Repository interface {
	GetAll() ([]Expense, error)
	GetByID(id uint) (Expense, error)
	Create(expense Expense) (Expense, error)
	Update(expense Expense) (Expense, error)
	Delete(id uint) error
}

type repository struct{ db *gorm.DB }

func NewRepository(db *gorm.DB) Repository {
	return &repository{db}
}

func (r *repository) GetAll() ([]Expense, error) {
	var items []Expense
	err := r.db.Order("occurred_at DESC, id DESC").Find(&items).Error
	return items, err
}

func (r *repository) GetByID(id uint) (Expense, error) {
	var item Expense
	err := r.db.First(&item, id).Error
	return item, err
}

func (r *repository) Create(expense Expense) (Expense, error) {
	err := r.db.Create(&expense).Error
	return expense, err
}

func (r *repository) Update(expense Expense) (Expense, error) {
	err := r.db.Save(&expense).Error
	return expense, err
}

func (r *repository) Delete(id uint) error {
	return r.db.Delete(&Expense{}, id).Error
}
