package structures

import "gorm.io/gorm"

type Artist struct {
	gorm.Model
	Name  string
	Genre string
}
