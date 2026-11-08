package card

import (
	"errors"
	"os"
	"path/filepath"
)

// CardStore 抽卡记录存储接口
type CardStore interface {
	Save(CardRecord) error
	Load() (CardRecord, error)
}

// CardStoreToFile 基于文件的抽卡记录存储
type CardStoreToFile struct {
	FilePath string
}

// Save 保存记录到文件, 文件不存在时创建
func (c *CardStoreToFile) Save(data CardRecord) error {
	if c.FilePath == "" {
		return errors.New("file path is empty")
	}
	if !data.Valid() {
		return errors.New("data is invalid")
	}
	if err := os.MkdirAll(filepath.Dir(c.FilePath), os.ModePerm); err != nil {
		return err
	}
	return os.WriteFile(c.FilePath, []byte(data.String()), os.ModePerm)
}

// Load 从文件加载记录
func (c *CardStoreToFile) Load() (CardRecord, error) {
	if c.FilePath == "" {
		return CardRecord{}, errors.New("file path is empty")
	}
	data, err := os.ReadFile(c.FilePath)
	if err != nil {
		return CardRecord{}, err
	}
	var record CardRecord
	if err := record.Parse(string(data)); err != nil {
		return CardRecord{}, err
	}
	return record, nil
}
