package tests

import (
	"fmt"
	"testing"
	"time"

	"github.com/psychof/SSO/tests/suite"

	"github.com/brianvoe/gofakeit/v7"
	"github.com/golang-jwt/jwt/v5"
	ssov1 "github.com/psychof/protos/gen/go/sso"
	"github.com/spf13/viper"
	"github.com/stretchr/testify/assert"
	"github.com/stretchr/testify/require"
)

const (
	emptyAppid  = 0
	appID       = 1
	appSecret   = "MIIBIjANBgkqhkiG9w0BAQEFAAOCAQ8AMIIBCgKCAQEAyBQpr5blmXHoHnkSo8HEksXaGF5SFZfUOFugOpE9xwWJNE9jAI/4NPtSfEgnFKA/AJlNmZAMgQHuRjpsmdvRPSwfGPHouxZWOEKvA2M5UUgNHn/11EiWuVbHPwTx/dIhVkUhtNac1dfwIrBpPHNh4DzhyuURJGKT1uZJV1YNcJgC9RF0vhN1nP2m341tXg/oGe1C8UBhnVOelezlPc/RQbhCiulAoP6oc6OMsH7JGDTy30/KW+xZYezWOnJR/G76K9Hu/nAv+j+vRG3PjaAtLAn9A3EWcYi3Re7r4l+EMutMeQM3mmkJNNDNiv22lDXNNynkCY7pCvFY9blnU1bdQIDAQAB"
	passDefault = 20
)

func Test_Register_Login_HappyPath(t *testing.T) {

	ctx, st := suite.New(t)

	email := gofakeit.Email()

	UseLogin := gofakeit.Username()
	UserName := gofakeit.Username()

	password := gofakeit.Password(true, true, false, false, false, passDefault)

	registerResponse, err := st.AuthClient.Register(ctx, &ssov1.RegisterRequest{
		UserEmail:    email,
		UserPassword: password,
		UserLogin:    UseLogin,
		UserName:     UserName,
	})

	require.NoError(t, err)
	assert.NotEmpty(t, registerResponse.GetUserId())

	loginResponse, errL := st.AuthClient.Login(ctx, &ssov1.LoginRequest{
		UserEmail:    email,
		UserPassword: password,
		AppId:        appID,
	})

	require.NoError(t, errL)

	loginTime := time.Now()

	token := loginResponse.GetAccesToken()

	require.NotEmpty(t, token)

	pablicKye, errP := ReadtEnvFile()

	require.NoError(t, errP)

	publicKye, errpp := jwt.ParseRSAPublicKeyFromPEM(pablicKye)

	require.NoError(t, errpp)

	tokenParsed, errT := jwt.Parse(token, func(token *jwt.Token) (any, error) {
		return publicKye, nil
	}, jwt.WithValidMethods([]string{jwt.SigningMethodRS256.Alg()}))

	require.NoError(t, errT)

	claims, ok := tokenParsed.Claims.(jwt.MapClaims)

	assert.True(t, ok)

	assert.Equal(t, registerResponse.GetUserId(), int64(claims["uid"].(float64)))
	assert.Equal(t, email, claims["email"].(string))
	assert.Equal(t, appID, int(claims["app_id"].(float64)))

	const deltaSecond = 1

	assert.InDelta(t, loginTime.Add(st.Cfg.TokenTTL).Unix(), claims["exp"].(float64), deltaSecond)

}

func ReadtEnvFile() ([]byte, error) {

	viper.SetConfigName(".")
	viper.SetConfigType("env")

	viper.AddConfigPath("../.env")

	if err := viper.ReadInConfig(); err != nil {
		if _, ok := err.(viper.ConfigFileNotFoundError); ok {
			return nil, fmt.Errorf("Config Error:%s", err)
		} else {
			return nil, fmt.Errorf("Config Error:%s", err)
		}
	}

	return []byte(viper.GetString("PUBLIC_PEM")), nil

}
