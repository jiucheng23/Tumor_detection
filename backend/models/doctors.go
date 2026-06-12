package models

import "tumor/config"

type Doctors struct {
	//gorm.Model 这个的作用是关于该表自动加上创建实现和更新时间
	Name     string `json:"name"`
	Username string `json:"username" gorm:"unique"` //账号
	Email    string `json:"email" gorm:"unique"`    //唯一检索，添加的时候不会出现相同的值，是唯一的，不能重复，添加相同的时候会报错
	Password string `json:"password"`
	Id       uint   `json:"id"`
	Phone    string `json:"phone"`
}

func GetDoctorByID(id uint) (*Doctors, error) {
	var doctor Doctors
	if err := config.DB.First(&doctor, id).Error; err != nil {
		return nil, err
	}
	return &doctor, nil
}
