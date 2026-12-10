package article

import "time"
type Article struct{
		ID int `json:"id" gorm:"primaryKey"` 
		Title string `json:"title" gorm:"size:120;not null"`
		Auther string `json:"auther" gorm:"size:120;not null"`
		Body string `json:"body" gorm:"size:500"`
		Published bool `json:"published" gorm:"column:published;not null;default:false"`
		CreatedAt time.Time `json:"created_at"`
		UpdatedAt time.Time `json:"updated_at"`
	}

type createArticleRequest struct {
	Title     string `json:"title" binding:"required,min=2"`
	Auther    string `json:"auther"`
	Body      string `json:"body" binding:"required,min=2"`
	Published bool   `json:"published"`
}

type patchArticleRequest struct {
	Title     *string `json:"title" binding:"omitempty,min=2"`
	Auther    *string `json:"auther" binding:"omitempty,min=2"`
	Body      *string `json:"body" binding:"omitempty,min=2"`
	Published *bool   `json:"published"`
}