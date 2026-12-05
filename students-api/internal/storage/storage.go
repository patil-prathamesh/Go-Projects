package storage

import (
	"students-api/internal/types"
)

type Storage interface {
	CreateStudent(name string, email string, age int) (int64, error)
	GetByID(id int64) (types.Student, error)
	GetAllStudents() ([]types.Student, error)
}
