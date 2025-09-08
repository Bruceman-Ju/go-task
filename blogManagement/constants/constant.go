package constants

type LogicStatus struct {
	Code    int
	Message string
}

var (
	Success            = LogicStatus{Code: 200, Message: "请求成功"}
	Failed             = LogicStatus{Code: 500, Message: "请求失败"}
	DbERROR            = LogicStatus{Code: 10000, Message: "数据库操作错误"}
	BcryptError        = LogicStatus{Code: 10001, Message: "密码加密错误"}
	UserNameExisted    = LogicStatus{Code: 10002, Message: "用户名已存在"}
	EmailExisted       = LogicStatus{Code: 10003, Message: "邮箱已存在"}
	UserNotFound       = LogicStatus{Code: 10004, Message: "用户不存在"}
	TokenError         = LogicStatus{Code: 10005, Message: "token错误"}
	UserNotLogin       = LogicStatus{Code: 10006, Message: "用户未登录"}
	ParameterError     = LogicStatus{Code: 10007, Message: "参数错误"}
	UserCantUpdatePost = LogicStatus{Code: 10008, Message: "用户无法修改别人的文章"}
	UserCantDeletePost = LogicStatus{Code: 10009, Message: "用户无法删除别人的文章"}
	PostNotExist       = LogicStatus{Code: 10010, Message: "文章不存在"}
)
