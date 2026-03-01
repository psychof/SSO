package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/viper"
)

func NewAccesToken(user_id int64, app_id int64, app_secret []byte, duration time.Duration) (string, error) {
	token := jwt.New(jwt.SigningMethodHS256)

	claims := token.Claims.(jwt.MapClaims)
	claims["uid"] = user_id
	claims["exp"] = time.Now().Add(duration).Unix()
	claims["app_id"] = app_id

	tokenString, err := token.SignedString(app_secret)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func NewRefreshToken(app_secret []byte, duration time.Duration) (string, error) {
	token := jwt.New(jwt.SigningMethodHS256)

	claims := token.Claims.(jwt.MapClaims)
	claims["exp"] = time.Now().Add(duration).Unix()

	tokenString, err := token.SignedString(app_secret)
	if err != nil {
		return "", err
	}

	return tokenString, err
}

func ReadtEnvFile() ([]byte, error) {

	viper.SetConfigName(".")
	viper.SetConfigType("env")

	viper.AddConfigPath("../SsoServices/.env")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			return nil, fmt.Errorf("Error read env file:%s", err)
		} else {
			return nil, fmt.Errorf("Error read env file:%s", err)
		}
	}

	return []byte(viper.GetString("PRIVATE_PEM")), nil

}
