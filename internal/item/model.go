package item

import "time"

// เติม tag gorm เพื่อบอกมันตอน auto migrate ว่าฟิลด์ไหนมีเงื่อนไขอะไร
type Item struct {
	ID        int    `json:"id" gorm:"primaryKey"`
	Name      string `json:"name" gorm:"size:120;not null"`
	Price     int    `json:"price" gorm:"not null;default:0"` 
	Availible bool   `json:"isAvailible" gorm:"column:availible;not null;default:false"`
	CreatedAt time.Time `json:"created_at"`
	UpdatedAt time.Time `json:"updated_at"`

}

type createItemRequest struct {
	Name      string `json:"name" binding:"required,min=2"`
	Price     int    `json:"price"`
	Availible bool   `json:"isAvailible"`
}

type patchItemRequest struct {
	Name      *string `json:"name" binding:"required,min=2"`
	Price     *int    `json:"price"`
	Availible *bool   `json:"isAvailible"`
}
