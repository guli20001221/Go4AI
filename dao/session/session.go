package session

import (
	"GopherAI/common/mysql"
	"GopherAI/model"
)

func GetSessionsByUserName(userName string) ([]model.Session, error) {
	var sessions []model.Session
	err := mysql.DB.Where("user_name = ?", userName).Order("created_at desc").Find(&sessions).Error
	return sessions, err
}

func CreateSession(session *model.Session) (*model.Session, error) {
	err := mysql.DB.Create(session).Error
	return session, err
}

func GetSessionByID(sessionID string) (*model.Session, error) {
	var session model.Session
	err := mysql.DB.Where("id = ?", sessionID).First(&session).Error
	return &session, err
}

func UpdateSessionTitle(sessionID string, title string) error {
	return mysql.DB.Model(&model.Session{}).Where("id = ?", sessionID).Update("title", title).Error
}

func DeleteSessionByIDAndUserName(sessionID string, userName string) error {
	return mysql.DB.Where("id = ? AND user_name = ?", sessionID, userName).Delete(&model.Session{}).Error
}
