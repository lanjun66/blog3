package models

import (
	"math"
	"server/models/enum"
	"time"
)

type User struct {
	Models
	Username       string                  `gorm:"size:32" json:"username"`
	Nickname       string                  `gorm:"size:32" json:"nickname"`
	Password       string                  `gorm:"size:64" json:"password"`
	Abstract       string                  `gorm:"size:256" json:"abstract"`
	Avatar         string                  `gorm:"size:256" json:"avatar"` // 头像
	Email          string                  `gorm:"size:256" json:"email"`
	OpenID         string                  `gorm:"size:64" json:"openID"` // 第三方登录的唯一ID
	RegisterSource enum.RegisterSourceType `json:"registerSource"`        // 注册来源
	Role           enum.RoleType           `json:"role"`                  // 1 管理员 2 普通用户 3 访客
	UserConf       *UserConf               `gorm:"foreignKey:UserID" json:"-"`
	IP             string                  `gorm:"size:32" json:"ip"`
	Addr           string                  `gorm:"size:256" json:"addr"`
}

func (u *User) CodeAge() int {
	sub := time.Now().Sub(u.CreatedAt)
	return int(math.Ceil(sub.Hours() / 24 / 365))
}

type UserConf struct {
	UserID             uint       `gorm:"unique" json:"userID"`
	User               User       `gorm:"foreignKey:UserID" json:"-"`
	LikeTags           []string   `gorm:"type:longtext;serializer:json" json:"likeTags"`
	UpdateUsernameData *time.Time `json:"updateUsernameData"` // 上次用户名修改时间
	PublicCollect      bool       `json:"publicCollect"`      // 公开收藏
	PublicFollow       bool       `json:"publicFollow"`       // 公开关注
	PublicFans         bool       `json:"publicFans"`         // 公开我的粉丝
	HomeStyleID        uint       `json:"homeStyleID"`        // 主页样式id
}
