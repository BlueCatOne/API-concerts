package handlers

import (
	"API/structures"

	"gorm.io/gorm"
)

func Get(db *gorm.DB) (bool, []structures.Artist) { // gorm.DB == base de données
	artists := []structures.Artist{}
	result := db.Find(&artists)
	if result.Error != nil {
		return false, []structures.Artist{}
	} else {
		return true, artists
	}
}

func GetID(db *gorm.DB, id int) (bool, structures.Artist) { // result = résultat de ta requête, a un result.Error qui te donne l'erreur
	artist := structures.Artist{}
	result := db.Where("id = ?", id).First(&artist) // .First = prend la 1ère valeur du résultat retourné
	if result.Error != nil {
		return false, structures.Artist{}
	} else {
		return true, artist
	}
}

func Post(db *gorm.DB, artist structures.Artist) bool {
	result := db.Create(&artist)
	if result.Error != nil {
		return false
	} else {
		return true
	}
}

func Put(db *gorm.DB, id uint, new_values structures.Artist) bool {
	new_values.ID = id
	result := db.Save(&new_values)
	if result.Error != nil {
		return false
	} else {
		return true
	}
}

func Delete(db *gorm.DB, id int) bool {
	artist := structures.Artist{}
	result := db.Where("id = ?", id).First(&artist)
	result_delete := db.Delete(&artist)
	if result.Error != nil || result_delete.Error != nil {
		return false
	} else {
		return true
	}
}
