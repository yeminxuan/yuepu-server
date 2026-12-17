package service

import (
	"errors"

	"music-8-pu-server/internal/dao"
	"music-8-pu-server/internal/model/entity"
	"music-8-pu-server/internal/model/req"
)

// ScoreService 曲谱业务
type ScoreService struct{}

// List 曲谱列表
func (ScoreService) List(username string) ([]entity.Score, error) {
	return dao.List(username)
}

// Detail 曲谱详情
func (ScoreService) Detail(id int64, username string) (*entity.Score, error) {
	if id <= 0 {
		return nil, errors.New("曲谱 id 不合法")
	}
	return dao.Detail(id, username)
}

// Save 保存曲谱
func (ScoreService) Save(r req.ScoreSaveReq, username string) (int64, error) {
	if r.Title == "" {
		return 0, errors.New("曲名不能为空")
	}
	if r.Content == "" {
		return 0, errors.New("曲谱内容不能为空")
	}
	return dao.Save(&entity.Score{
		ID: r.ID, Type: r.Type, Version: r.Version,
		Title:    r.Title,
		Artist:   r.Artist,
		Content:  r.Content,
		Username: username,
	})
}

// Delete 删除曲谱
func (ScoreService) Delete(id int64, username string) error {
	if id <= 0 {
		return errors.New("曲谱 id 不合法")
	}
	return dao.Delete(id, username)
}
