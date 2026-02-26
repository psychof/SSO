package jwt

import (
	"fmt"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/viper"
)

func NewAccesToken(user_id int64, app_id int64, duratiom time.Duration) (string, error) {
	token := jwt.New(jwt.SigningMethodRS256)

	claims := token.Claims.(jwt.MapClaims)
	claims["uid"] = user_id
	claims["exp"] = time.Now().Add(duratiom).Unix()
	claims["app_id"] = app_id

	pem, err := ReadtEnvFile()
	if err != nil {
		return "", err
	}

	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(pem)
	if err != nil {
		return "", err
	}

	tokenString, err := token.SignedString(privateKey)
	if err != nil {
		return "", err
	}

	return tokenString, nil
}

func NewRefreshToken(duration time.Duration) (string, error) {
	token := jwt.New(jwt.SigningMethodPS512)

	pem, err := ReadtEnvFile()
	if err != nil {
		return "", err
	}

	privateKey, err := jwt.ParseRSAPrivateKeyFromPEM(pem)

	if err != nil {
		return "", err
	}

	tokenString, err := token.SignedString(privateKey)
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
