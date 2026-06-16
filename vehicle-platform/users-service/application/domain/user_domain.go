package domain

import (
	"crypto/md5"
	"encoding/hex"
)

type TypeAccess string

const (
	AccessUser TypeAccess = "USER"
	AccessAdmin  TypeAccess = "ADMIN"
	AccessManager  TypeAccess = "MANAGER"
)

type UserDomain struct {
	Id       	string
	Email    	string
	Password 	string
	Name     	string
	AccessLevel TypeAccess
}

func (ud *UserDomain) EncryptPassword() {
	hash := md5.New()
	defer hash.Reset()
	hash.Write([]byte(ud.Password))
	ud.Password = hex.EncodeToString(hash.Sum(nil))
}