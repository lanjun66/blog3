// models/enum/relationship_enum/enter.go
package relationship_enum

type Relationship int8

/*
陌生人 ----- 双方都未关注
已关注 ------ 关注对方，对方未关注你
粉丝  ------  对方关注你
好友  ------  相互关注
*/
const (
	RelationStranger Relationship = iota + 1
	RelationFocus
	RelationFans
	RelationFriend
)
