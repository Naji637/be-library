package helper

import (
	"be-library/app/model"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"errors"
	"os"
	"strconv"
	"time"

	"gorm.io/gorm"
)

const defaultSessionHour = 6

var errorSessionNotFound = errors.New("Session Tidak Ditemukan Atau Session Habis")

func SessionMaxAge() int {
	hours := defaultSessionHour
	if v := os.Getenv("SESSION_HOUR"); v != "" {
		if parsed, err := strconv.Atoi(v); err == nil && parsed > 0 {
			hours = parsed
		}
	}
	return hours * 3600
}

func newSessionToken() (string, error) {
	buffer := make([]byte, 32)
	if _, err := rand.Read(buffer); err != nil {
		return "", err
	}
	return base64.RawURLEncoding.EncodeToString(buffer), nil

}

func hashSessionToken(token string) string {
	sum := sha256.Sum256([]byte(token))
	return hex.EncodeToString(sum[:])
}

func CreateSession(db *gorm.DB, officerId string) (string, error) {
	token, err := newSessionToken()
	if err != nil {
		return "", err
	}
	session := model.Session{
		TokenHash: hashSessionToken(token),
		OfficerId: officerId,
		ExpiredAt: time.Now().UTC().Add(time.Duration(SessionMaxAge()) * time.Second),
	}
	if err := db.Create(&session).Error; err != nil {
		return "", err
	}
	return token, nil

}

func FindSession(db *gorm.DB, token string) (model.Session, error) {
	var session model.Session
	db.Where("token_hash=? and expired_at>?", hashSessionToken(token), time.Now().UTC()).Find(&session)
	if session.ID == "" {
		return model.Session{}, errorSessionNotFound
	}
	return session, nil
}

func DeleteSession(db *gorm.DB, token string) error {
	return db.Unscoped().Where("token_hash=?", hashSessionToken(token)).Delete(&model.Session{}).Error
}

func DeleteExpiredSession(db *gorm.DB) error {
	return db.Unscoped().Where("expired_at<=?", time.Now().UTC()).Delete(&model.Session{}).Error
}
