package services

import (
	"12306/database"
	"12306/models"
	"12306/utils"
	"errors"
	"strconv"
)

type UserService struct{}

var UserSrv = new(UserService)

// 用户注册
func (us *UserService) Register(req *models.UserRegisterRequest) (*models.User, error) {
	db := database.GetDB()

	// 检查用户名是否已存在
	var existingUser models.User
	if err := db.Where("username = ?", req.Username).First(&existingUser).Error; err == nil {
		return nil, errors.New("用户名已存在")
	}

	// 检查手机号是否已存在
	if err := db.Where("phone = ?", req.Phone).First(&existingUser).Error; err == nil {
		return nil, errors.New("手机号已存在")
	}

	// 创建用户
	user := &models.User{
		Username: req.Username,
		Password: utils.HashPassword(req.Password),
		Phone:    req.Phone,
		Email:    req.Email,
		RealName: req.RealName,
		// 处理身份证号为空的情况 - 设置为NULL避免UNIQUE约束冲突
		IDCard: req.IDCard,
	}

	// 如果身份证号为空，设置为NULL（在MySQL中NULL不违反UNIQUE约束）
	if user.IDCard == "" {
		user.IDCard = ""
	}

	if err := db.Create(user).Error; err != nil {
		return nil, err
	}

	// 清除密码字段再返回
	user.Password = ""
	return user, nil
}

// 用户登录
func (us *UserService) Login(req *models.UserLoginRequest) (string, *models.User, error) {
	db := database.GetDB()

	var user models.User
	if err := db.Where("username = ?", req.Username).First(&user).Error; err != nil {
		return "", nil, errors.New("用户名或密码错误")
	}

	// 验证密码
	if !utils.CheckPassword(req.Password, user.Password) {
		return "", nil, errors.New("用户名或密码错误")
	}

	// 生成token
	token := utils.GenerateToken(user.ID)

	// 清除密码字段
	user.Password = ""

	return token, &user, nil
}

// 根据token获取用户
func (us *UserService) GetUserByToken(token string) (*models.User, error) {
	// 移除Bearer前缀（如果存在）
	if len(token) > 7 && token[:7] == "Bearer " {
		token = token[7:]
	}

	// 尝试将token解析为用户ID
	userID, err := strconv.ParseUint(token, 10, 64)
	if err != nil {
		// 如果解析失败，返回错误而不是默认用户
		return nil, errors.New("无效的认证令牌")
	}

	return us.GetUserByID(uint(userID))
}

// 根据ID获取用户
func (us *UserService) GetUserByID(id uint) (*models.User, error) {
	db := database.GetDB()

	var user models.User
	if err := db.First(&user, id).Error; err != nil {
		return nil, err
	}

	user.Password = ""
	return &user, nil
}
