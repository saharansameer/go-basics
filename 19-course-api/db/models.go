package db

type AuthorModel struct {
	Fullname string `json:"fullname"`
	Website  string `json:"website"`
}

type CourseModel struct {
	Id     string       `json:"id"`
	Name   string       `json:"name"`
	Price  string       `json:"price"`
	Author *AuthorModel `json:"author"`
}

func (c *CourseModel) IsValid() bool {
	if c.Name == "" || c.Price == "" || c.Author == nil || c.Author.Fullname == "" || c.Author.Website == "" {
		return false
	}

	return true
}