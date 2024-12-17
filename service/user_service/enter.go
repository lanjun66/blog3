// service/user_service/enter.go
package user_service

import "server/models"

type UserService struct {
	user models.User
}

func NewUserService(user models.User) *UserService {
	return &UserService{user: user}
}
