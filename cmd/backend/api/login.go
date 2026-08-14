package api

import (
	"fmt"
	"net/http"
	"sync"
	"time"

	apollo "git.in.zhihu.com/go/cafe/config"
	"github.com/gorilla/securecookie"

	"github.com/gin-gonic/gin"
)

var (
	UserLoginedSesionId = "TowerUserSession"
	PreRequestURI       = "PreRequestURI"
	ProviderUrl         = "https://staff.zhihu.com/oidc"
	SecureCookie        *securecookie.SecureCookie
	sessionInit         sync.Once
	ClientID            = "6785cbb763e8a29f78811fb8"
)

func (r *api) getUser(c *gin.Context) {

	userSession, err := getUserSession(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, r.createResponseWithErr(err))
		return
	}
	c.JSON(http.StatusOK, r.createResponseWithPayload(userSession.Name))
}

func (r *api) login(c *gin.Context) {
	preUrl := c.DefaultQuery("pre_url", "/")
	u, err := getOAuthUrl(c.Request.Host, c.Request.URL.Path)
	if err != nil {
		c.JSON(http.StatusBadRequest, r.createResponseWithErr(err))
		return
	}

	c.SetCookie(PreRequestURI, preUrl, 3600, "/", "", false, true)
	c.Redirect(http.StatusFound, u)
}

func (r *api) mustLogin(c *gin.Context) {
	us, err := getUserSession(c)
	if err != nil {
		c.JSON(http.StatusUnauthorized, r.createResponseWithErr(err))
		return
	}
	if us.IsExpired() {
		c.JSON(http.StatusUnauthorized, r.createResponseWithCustomErr("session is expired"))
		return
	}

	if us.Name == "" {
		c.JSON(http.StatusUnauthorized, r.createResponseWithCustomErr("user is unknown"))
		return
	}

	setCurrentUser(c, us.Name)
	c.Next()
}

type userSession struct {
	Id        int64  `json:"id"`
	Name      string `json:"name"`
	ExpiredAt int64  `json:"expiredAt"`
}

func (us *userSession) IsExpired() bool {
	if us.ExpiredAt < time.Now().Unix() {
		return true
	}
	return false
}

func getSecureCookie() *securecookie.SecureCookie {
	sessionInit.Do(func() {
		oAuthHashKey := apollo.GetString("OAuthHashKey", "")
		oAuthBlockKey := apollo.GetString("OAuthBlockKey", "")
		SecureCookie = securecookie.New([]byte(oAuthHashKey), []byte(oAuthBlockKey))
		SecureCookie.MaxAge(0)
	})
	return SecureCookie
}

func getUserSession(c *gin.Context) (*userSession, error) {
	encodedSession, _ := c.Cookie(UserLoginedSesionId)
	if len(encodedSession) == 0 {
		return nil, fmt.Errorf("user not logined")
	}
	u := &userSession{}
	if err := getSecureCookie().Decode(UserLoginedSesionId, encodedSession, u); err != nil {
		return nil, fmt.Errorf("cookie decode fail: %s", err)
	}
	return u, nil
}

func setUserSession(c *gin.Context, u *userSession) error {
	if u == nil {
		return fmt.Errorf("user session is nil")
	}
	encodedSession, err := getSecureCookie().Encode(UserLoginedSesionId, u)
	if err != nil {
		return err
	}
	c.SetCookie(UserLoginedSesionId, encodedSession, 7*24*60*60, "/", "", false, true)
	return nil
}

func setCurrentUser(c *gin.Context, user string) {
	c.Set("currentUser", user)
}

func getCurrentUser(c *gin.Context) string {
	return c.GetString("currentUser")
}
