package user

type User struct {
	Name     string
	LastName string
	Age      int8
	Phone    int32
	Status   string
	Sex      string
	Email    Email
}

const ACTIVE = "active"

func (u *User) IsActive() bool {
	return u.Status == ACTIVE
}

func (u User) ToDomainUser() {
	// vemos si lo necesito, por ejemplo para mapear desde DTO a dominio, o del request al dominio
}
