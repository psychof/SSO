package jwt

import (
	"fmt"
	"github.com/psychof/SSO/internal/domain/models"
	"time"

	"github.com/golang-jwt/jwt/v5"
	"github.com/spf13/viper"
)

func NewAccesToken(user models.User, app models.App, duratiom time.Duration) (string, error) {
	token := jwt.New(jwt.SigningMethodRS256)

	claims := token.Claims.(jwt.MapClaims)
	claims["uid"] = user.ID
	claims["email"] = user.Email
	claims["exp"] = time.Now().Add(duratiom).Unix()
	claims["app_id"] = app.ID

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


func ReadtEnvFile() ([]byte, error) {

	viper.SetConfigName(".")
	viper.SetConfigType("env")

	viper.AddConfigPath("../SsoServices/.env")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			return nil, fmt.Errorf("Config Error:%s", err)
		} else {
			return nil, fmt.Errorf("Config Error:%s", err)
		}
	}

	return []byte(viper.GetString("PRIVATE_PEM")), nil

}
