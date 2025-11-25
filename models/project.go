package models
import "gorm.io/gorm"
type Project struct {
 gorm.Model
 FirstName string `json:"first_name"`
 LastName string `json:"last_name"`
 Age int `json:"age"`
}