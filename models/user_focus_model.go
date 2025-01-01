// models/user_focus_model.go
package models

import (
	"server/global"
	"server/models/enum/relationship_enum"
)

type UserFocus struct {
	Models
	UserID      uint `json:"userID"`
	User        User `gorm:"foreignKey:UserID" json:"-"`
	FocusUserID uint `json:"focusUserID"` // 关注的用户
	FocusUser   User `gorm:"foreignKey:FocusUserID" json:"-"`
}

func CalUserRelationShip(A, B uint) (t relationship_enum.Relationship) {
	// 用户2 用户1是什么关系
	var userFocusList []UserFocus
	global.DB.Find(&userFocusList, "(user_id = ? and focus_user_id = ?) or (focus_user_id = ? and user_id = ?)", A, B, A, B)
	if len(userFocusList) == 2 {
		return relationship_enum.RelationFriend
	}
	if len(userFocusList) == 0 {
		return relationship_enum.RelationStranger
	}
	focus := userFocusList[0]
	if focus.FocusUserID == A {
		return relationship_enum.RelationFans
	}
	return relationship_enum.RelationFocus
}

func CalUserPatchRelationShip(A uint, BList []uint) (m map[uint]relationship_enum.Relationship) {
	m = make(map[uint]relationship_enum.Relationship)
	var userFocusList []UserFocus
	global.DB.Find(&userFocusList,
		"(user_id = ? and focus_user_id in ?) or (focus_user_id = ? and user_id in ?)",
		A, BList, A, BList)

	for _, B := range BList {
		// B 与 A 关系
		m[B] = relationship_enum.RelationStranger
		var count int
		for _, model := range userFocusList {
			if model.FocusUserID == B {
				m[B] = relationship_enum.RelationFocus
				count++
			}
			if model.UserID == B {
				m[B] = relationship_enum.RelationFans
				count++
			}
		}
		if count == 2 {
			m[B] = relationship_enum.RelationFriend
		}
	}
	return
}
