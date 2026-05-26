package service

import (
	"wallet-service/internal/model"
	"wallet-service/internal/repository"
	"wallet-service/internal/utils"

	"golang.org/x/crypto/bcrypt"

)

func Signup(req model.SignupRequest) (*model.User, error) {

	hashedPassword, err := bcrypt.GenerateFromPassword(
		[]byte(req.Password),
		bcrypt.DefaultCost,
	)

	if err != nil {
		return nil, err
	}

	user := &model.User{
		Name:         req.Name,
		Email:        req.Email,
		PasswordHash: string(hashedPassword),
	}

	err = repository.CreateUser(user)
	if err != nil {
		return nil, err
	}

	err = repository.CreateWallet(user.ID)
	if err != nil {
		return nil, err
	}

	return user, nil
}

func Login(req model.LoginRequest) (string, error) {

	user, err := repository.GetUserByEmail(req.Email)
	if err != nil {
		return "", err
	}

	err = bcrypt.CompareHashAndPassword(
		[]byte(user.PasswordHash),
		[]byte(req.Password),
	)

	if err != nil {
		return "", err
	}

	token, err := utils.GenerateToken(user.ID)
	if err != nil {
		return "", err
	}

	return token, nil
}
