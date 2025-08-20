package models

import (
	"github.com/sirupsen/logrus"
	"gorm.io/gorm"
	"math"
	"reflect"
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
	ArticleList    []Article               `gorm:"foreignKey:UserID" json:"-"`
	LoginList      []UserLogin             `gorm:"foreignKey:UserID" json:"-"`
}

func (u *User) CodeAge() int {
	sub := time.Now().Sub(u.CreatedAt)
	return int(math.Ceil(sub.Hours() / 24 / 365))
}

func (u User) GetID() uint {
	return u.ID
}

// 在 models.User 中添加方法
func (u *User) AfterCreate(tx *gorm.DB) (err error) {
	err = tx.Create(&UserConf{
		UserID:        u.ID,
		PublicCollect: true,
		PublicFollow:  true,
		PublicFans:    true,
		HomeStyleID:   1,
	}).Error
	err = tx.Create(&UserMessageConf{
		UserID:               u.ID,
		PublicCommentMessage: true,
		PublicDiggMessage:    true,
		PublicPrivateChat:    true,
	}).Error
	return err
}

func (u *User) BeforeDelete(tx *gorm.DB) (err error) {
	var list = []any{
		Article{},
		ArticleDigg{},
		Category{},
		Collect{},
		Comment{},
		CommentDigg{},
		Log{},
		UserArticleCollect{},
		UserArticleWatchHistory{},
		UserFocus{},
		UserGlobalNotification{},
		UserLogin{},
		UserTopArticle{},
	}
	for _, model := range list {
		count := tx.Delete(&model, "user_id = ?", u.ID).RowsAffected
		logrus.Infof("删除 %s 成功 %d条", reflect.TypeOf(model).Name(), count)
	}
	var chatList []Chat
	tx.Find(&chatList, "send_user_id = ? or rev_user_id = ?", u.ID, u.ID).Delete(&chatList)
	logrus.Infof("删除关联对话 %d条", len(chatList))

	var msgList []Message
	tx.Find(&chatList, "rev_user_id = ?", u.ID).Delete(&msgList)
	logrus.Infof("删除关联消息 %d条", len(msgList))
	return nil
}

type UserConf struct {
	UserID             uint       `gorm:"primaryKey;unique" json:"userID"`
	User               User       `gorm:"foreignKey:UserID" json:"-"`
	LikeTags           []string   `gorm:"type:longtext;serializer:json" json:"likeTags"`
	UpdateUsernameDate *time.Time `json:"updateUsernameDate"` // 上次用户名修改时间
	PublicCollect      bool       `json:"publicCollect"`      // 公开收藏
	PublicFollow       bool       `json:"publicFollow"`       // 公开关注
	PublicFans         bool       `json:"publicFans"`         // 公开我的粉丝
	HomeStyleID        uint       `json:"homeStyleID"`        // 主页样式id
	LookCount          int        `json:"lookCount"`          // 主页访问次数
}
