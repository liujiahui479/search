package api

import (
	"encoding/json"
	"fmt"
	"git.in.zhihu.com/ad-engine/tower/cmd/backend/model/table"
	"io/ioutil"
	"net/http"
	"net/url"
	"strings"
	"time"

	"git.in.zhihu.com/go/cafe/config"
	"github.com/gin-gonic/gin"
)

type AuthingUserInfo struct {
	Email         string `json:"email"`
	EmailVerified bool   `json:"email_verified"`
	Username      string `json:"username"`
	Sub           string `json:"sub"`
}

func (r *api) oAuth(c *gin.Context) {
	code := c.Query("code")
	assessToken, err := getOAuthToken(code, c.Request.Host, c.Request.URL.Path)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}
	AuthUser, err := getOAuthUser(assessToken)
	if err != nil || AuthUser == nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	if len(AuthUser.Email) == 0 {
		c.JSON(http.StatusBadRequest, r.createResponseWithCustomErr("user info miss take"))
		return
	}

	var user table.User
	err = r.db.Find(&user, "user_name=?", AuthUser.Username).Error
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}
	if user.ID == 0 {
		err = r.db.Model(&table.User{}).Create(&table.User{
			Name:  AuthUser.Username,
			Email: AuthUser.Email,
		}).Error
		if err != nil {
			c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
			return
		}
	}

	userSession := &userSession{
		Name:      AuthUser.Username,
		ExpiredAt: time.Now().Add(7 * 24 * time.Hour).Unix(),
	}
	if err := setUserSession(c, userSession); err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	preUri, _ := c.Cookie(PreRequestURI)
	if preUri == "" {
		preUri = "/"
	}

	c.SetCookie(PreRequestURI, preUri, -1, "/", "", false, true)
	c.Redirect(http.StatusFound, preUri)
}

func getOAuthUrl(host, path string) (string, error) {
	u, err := url.Parse(ProviderUrl)
	if err != nil {
		return "", err
	}
	u.Path += "/auth"

	q := u.Query()
	q.Add("response_type", "code")
	q.Add("client_id", ClientID)
	q.Add("redirect_uri", fmt.Sprintf("http://%s%s", host, strings.Replace(path, "login", "oAuth", 1)))
	q.Add("scope", "openid username email")
	u.RawQuery = q.Encode()
	return u.String(), nil
}

func getOAuthToken(code string, host, path string) (string, error) {
	u, err := url.Parse(ProviderUrl)
	if err != nil {
		return "", err
	}
	u.Path += "/token"

	q := u.Query()
	q.Add("code", code)
	q.Add("grant_type", "authorization_code")
	q.Add("client_id", ClientID)
	q.Add("client_secret", config.GetString("ClientSecret", ""))
	q.Add("scope", "openid username email")
	q.Add("redirect_uri", fmt.Sprintf("http://%s%s", host, path))

	body := strings.NewReader(q.Encode())
	tokenReq, _ := http.NewRequest(http.MethodPost, u.String(), body)
	tokenReq.Header.Set("User-Agent", "Mozilla/5.0 (compatible; ABrowse 0.4; Syllable)")
	tokenReq.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(tokenReq)
	if err != nil {
		return "", err
	}
	defer resp.Body.Close()
	data, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return "", err
	}
	var respS struct {
		Token string `json:"access_token"`
	}
	if err := json.Unmarshal(data, &respS); err != nil {
		return "", err
	}
	return respS.Token, nil
}

func getOAuthUser(accessToken string) (*AuthingUserInfo, error) {
	u, err := url.Parse(ProviderUrl)
	if err != nil {
		return nil, err
	}
	u.Path += "/me"

	req, _ := http.NewRequest(http.MethodGet, u.String(), nil)
	req.Header.Set("Authorization", "Bearer "+accessToken)
	req.Header.Set("User-Agent", "Mozilla/5.0 (compatible; ABrowse 0.4; Syllable)")
	req.Header.Set("Content-Type", "application/x-www-form-urlencoded")
	resp, err := http.DefaultClient.Do(req)
	if err != nil {
		return nil, err
	}
	defer resp.Body.Close()

	data, err := ioutil.ReadAll(resp.Body)
	if err != nil {
		return nil, err
	}

	respS := &AuthingUserInfo{}
	if err = json.Unmarshal(data, respS); err != nil {
		return nil, err
	}
	return respS, nil
}
