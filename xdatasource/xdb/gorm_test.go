package xdb

import (
	"context"
	"encoding/csv"
	"fmt"
	"github.com/go-kratos/kratos/v2/config"
	"github.com/infinitas-plus/zw-go-kit/xconfig"
	"github.com/infinitas-plus/zw-go-kit/xenv"
	"github.com/spf13/cast"
	"github.com/xuri/excelize/v2"
	"gorm.io/gorm"
	"io"
	"log"
	"net/url"
	"os"
	"strings"
	"testing"
	"time"
)

type Config struct {
	Bootstrap *xconfig.Bootstrap `json:"bootstrap"`
}

func TestNew(t *testing.T) {
	c := config.New(
		config.WithSource(
			xconfig.AssignConfigFile(func() string {
				return xenv.Workdir() + "/../../xconfig/config.local.yaml"
			})...,
		),
	)

	defer c.Close()

	if err := c.Load(); err != nil {
		panic(err)
	}

	var bc Config
	if err := c.Scan(&bc); err != nil {
		panic(err)
	}

	NewBaseRepository(bc.Bootstrap)
}

type Demo struct {
	Id   int    `gorm:"column:id" db:"id" json:"id" form:"id"`
	Name string `gorm:"column:name" db:"name" json:"name" form:"name"`
}

func (d *Demo) TableName() string {
	return "demo"
}

func TestSave(t *testing.T) {
	db := NewBaseRepository(nil)
	rst := db.Save(context.Background(), &Demo{
		Name: "pzs-pzs-pzs",
	})
	err := GetError(rst)
	if err != nil {
		panic(err)
	}
}

func TestFindById(t *testing.T) {
	db := NewBaseRepository(nil)
	out := new(Demo)
	err := db.GetOneById(context.Background(), out, 1)
	if err != nil {
		panic(err)
	}
	fmt.Printf("%v", out)
}

func TestNotFound(t *testing.T) {
	db := NewBaseRepository(nil)
	out := new(Demo)
	err := db.GetOneById(context.Background(), out, 10)
	if IsRecordNotFoundErrorByError(err) {
		println("not found")
	}
}

func Test_Transaction1(t *testing.T) {
	db := NewBaseRepository(nil)

	err := db.InnerDB().Transaction(func(tx *gorm.DB) error {
		err := tx.WithContext(context.Background()).Create(&Demo{
			Name: "pzs-pzs-pppp333",
		}).Error
		if err != nil {
			return err
		}
		err = tx.WithContext(context.Background()).Create(&Demo{
			Name: "pzs-pzs-ppp444",
		}).Error
		if err != nil {
			return err
		}
		return nil
	})
	if err != nil {
		panic(err)
	}
}

func Test_Transaction2(t *testing.T) {
	db := NewBaseRepository(nil)
	tx := db.InnerDB().Begin()
	err := tx.Create(&Demo{
		Name: "pzs-pzs-pppp111",
	}).Error
	if err != nil {
		tx.Rollback()
	}
	tx.Commit()

}

func TestNotFoundErr(t *testing.T) {
	rst := IsRecordNotFoundErrorByError(nil)
	println(rst)
}

func TestA(t *testing.T) {

	println(strings.TrimRight("/iam/", "/"))

	parse, err := url.Parse("http://localhost:8091/iam#iam/callback")
	if err != nil {
		panic(err)
	}
	fmt.Println(parse)
}

type Users struct {
	Id             int64  `gorm:"column:id;primary_key;AUTO_INCREMENT" json:"id"`
	Name           string `gorm:"column:name;NOT NULL" json:"name"`                             // 姓名
	Mobile         string `gorm:"column:mobile" json:"mobile"`                                  // 用户手机号
	CountryCode    string `gorm:"column:country_code;default:0;NOT NULL" json:"country_code"`   // 国家码
	PhoneNumber    string `gorm:"column:phone_number;NOT NULL" json:"phone_number"`             // 手机号不含国家码
	Email          string `gorm:"column:email" json:"email"`                                    // 用户邮箱
	Avatar         string `gorm:"column:avatar;NOT NULL" json:"avatar"`                         // 头像
	City           string `gorm:"column:city" json:"city"`                                      // 城市
	Company        string `gorm:"column:company;NOT NULL" json:"company"`                       // 公司
	Post           string `gorm:"column:post" json:"post"`                                      // 职位
	SecurityVerify int    `gorm:"column:security_verify;default:0" json:"security_verify"`      // 安全验证
	SetPwdCount    int64  `gorm:"column:set_pwd_count;default:0;NOT NULL" json:"set_pwd_count"` // 用户修改密码的次数
	Status         string `gorm:"column:status" json:"status"`                                  // 状态{启用,禁用}
	CreatedAt      int64  `gorm:"column:created_at;NOT NULL" json:"created_at"`                 // 创建时间
	UpdatedAt      int64  `gorm:"column:updated_at" json:"updated_at"`                          // 修改时间
	Bd             int    `gorm:"column:bd;default:0" json:"bd"`                                // 是否是BD(0 false 1true)
	UserId         string `gorm:"column:user_id;NOT NULL" json:"user_id"`                       // user-center的userId
	Country        string `gorm:"column:country;NOT NULL" json:"country"`                       // 国家码(CN)
}

func (m *Users) TableName() string {
	return "t_users"
}

type SecurityRules struct {
	Id                    int64 `gorm:"column:id;primary_key;AUTO_INCREMENT" json:"id"`
	AdminUserId           int64 `gorm:"column:admin_user_id;NOT NULL" json:"admin_user_id"`                                 // 管理用户id
	AllowedPcMaxCount     int64 `gorm:"column:allowed_pc_max_count;default:0;NOT NULL" json:"allowed_pc_max_count"`         // 允许PC设备的最大数量
	AllowedMobileMaxCount int64 `gorm:"column:allowed_mobile_max_count;default:0;NOT NULL" json:"allowed_mobile_max_count"` // 允许手机设备的最大数量
	AllowedIpadMaxCount   int64 `gorm:"column:allowed_ipad_max_count;default:0;NOT NULL" json:"allowed_ipad_max_count"`     // 允许ipad的最大数量
	CreatedAt             int64 `gorm:"column:created_at" json:"created_at"`                                                // 创建时间
	UpdatedAt             int64 `gorm:"column:updated_at" json:"updated_at"`                                                // 修改时间
}

func (m *SecurityRules) TableName() string {
	return "t_security_rules"
}

type Accounts struct {
	Id        int64  `gorm:"column:id;primary_key;AUTO_INCREMENT" json:"id"`
	UserId    int64  `gorm:"column:user_id;NOT NULL" json:"user_id"` // 用户id
	Type      string `gorm:"column:type;NOT NULL" json:"type"`       // 账户类型：用户名username，邮箱email，电话mobile
	Name      string `gorm:"column:name;NOT NULL" json:"name"`       // 账户名
	CreatedAt int64  `gorm:"column:created_at" json:"created_at"`    // 创建时间
}

func (m *Accounts) TableName() string {
	return "t_accounts"
}

func TestCreateUser(t *testing.T) {
	db := NewBaseRepository(&xconfig.Bootstrap{
		Data: &xconfig.Data{
			Database: &xconfig.Database{
				DSN: "root:my-secret-pw-iAstCRj@tcp(macmini:3307)/iam_p_mock",
			},
		},
	})

	cache := make(map[string]string)

	users := readXlsx()
	begin := db.InnerDB().Begin()
	for _, u := range users {

		_, ok := cache[u.Mobile]
		if ok {
			continue
		}
		if u.Country != "CA" {
			continue
		}
		cache[u.Mobile] = u.Mobile

		save := begin.Save(u)
		err := GetError(save)
		if err != nil {
			begin.Rollback()
			break
		}

		//if u.Email != "" {
		//	g := begin.Save(&Accounts{
		//		UserId:    u.Id,
		//		Type:      "email",
		//		Name:      strings.ToLower(u.Email),
		//		CreatedAt: time.Now().Unix(),
		//	})
		//	err = GetError(g)
		//	if err != nil {
		//		begin.Rollback()
		//		break
		//	}
		//}
		g2 := begin.Save(&SecurityRules{
			AdminUserId:           u.Id,
			AllowedPcMaxCount:     1,
			AllowedMobileMaxCount: 1,
			AllowedIpadMaxCount:   1,
			CreatedAt:             time.Now().Unix(),
			UpdatedAt:             time.Now().Unix(),
		})
		err = GetError(g2)
		if err != nil {
			begin.Rollback()
			break
		}
	}

	begin.Commit()

	begin = db.InnerDB().Begin()
	for _, u := range users {

		_, ok := cache[u.Mobile]
		if ok {
			continue
		}
		if u.Country == "CA" {
			continue
		}
		cache[u.Mobile] = u.Mobile

		save := begin.Save(u)
		err := GetError(save)
		if err != nil {
			begin.Rollback()
			break
		}

		//if u.Email != "" {
		//	g := begin.Save(&Accounts{
		//		UserId:    u.Id,
		//		Type:      "email",
		//		Name:      strings.ToLower(u.Email),
		//		CreatedAt: time.Now().Unix(),
		//	})
		//	err = GetError(g)
		//	if err != nil {
		//		begin.Rollback()
		//		break
		//	}
		//}
		g2 := begin.Save(&SecurityRules{
			AdminUserId:           u.Id,
			AllowedPcMaxCount:     1,
			AllowedMobileMaxCount: 1,
			AllowedIpadMaxCount:   1,
			CreatedAt:             time.Now().Unix(),
			UpdatedAt:             time.Now().Unix(),
		})
		err = GetError(g2)
		if err != nil {
			begin.Rollback()
			break
		}
	}

	begin.Commit()

}

func TestCSV(t *testing.T) {
	readCsv()
}

func readCsv() []*Users {

	csvfile, err := os.Open("0506.xlsx")
	if err != nil {
		log.Fatalln("Couldn't open the csv file", err)
	}
	defer csvfile.Close()

	// Parse the file
	r := csv.NewReader(csvfile)

	i := 0
	// Iterate through the records

	var rst []*Users
	cache := make(map[string]string)
	for {
		// Read each record from csv
		record, err := r.Read()
		if err == io.EOF {
			break
		}
		if i == 0 {
			i++
			continue
		}
		i++
		if err != nil {
			log.Fatal(err)
		}
		_, ok := cache[record[2]]
		if ok {
			continue
		}
		cache[record[2]] = "1"
		rst = append(rst, &Users{
			Name:           record[5],
			Mobile:         fmt.Sprintf("%s%s", record[16], record[2]),
			CountryCode:    strings.TrimPrefix(record[16], "+"),
			PhoneNumber:    record[2],
			Email:          strings.ToLower(record[11]),
			Avatar:         "",
			City:           "",
			Company:        "FANTUAN",
			Post:           "",
			SecurityVerify: 1,
			SetPwdCount:    1,
			Status:         "enabled",
			CreatedAt:      time.Now().Unix(),
			UpdatedAt:      time.Now().Unix(),
			Bd:             1,
			UserId:         record[1],
			Country:        record[12],
		})
	}

	return rst
}

func readXlsx() []*Users {
	f, err := excelize.OpenFile("0516.xlsx")
	if err != nil {
		fmt.Println(err)
		return nil
	}
	defer func() {
		// Close the spreadsheet.
		if err := f.Close(); err != nil {
			fmt.Println(err)
		}
	}()
	// Get all the rows in the Sheet1.
	rows, err := f.GetRows("查询结果")
	if err != nil {
		fmt.Println(err)
		return nil
	}
	var rst []*Users
	for i, row := range rows {
		if i == 0 {
			continue
		}
		u := &Users{
			Name:           row[1],
			Mobile:         fmt.Sprintf("%s%s", row[3], row[2]),
			CountryCode:    strings.TrimPrefix(row[3], "+"),
			PhoneNumber:    row[2],
			Email:          row[5],
			Avatar:         "",
			City:           "",
			Company:        "FANTUAN",
			Post:           "",
			SecurityVerify: cast.ToInt(row[6]),
			SetPwdCount:    1,
			Status:         "enabled",
			CreatedAt:      time.Now().Unix(),
			UpdatedAt:      time.Now().Unix(),
			Bd:             cast.ToInt(row[7]),
			UserId:         row[0],
			Country:        row[4],
		}
		rst = append(rst, u)
	}
	return rst
}

func TestXlsx(t *testing.T) {
	readXlsx()
}
