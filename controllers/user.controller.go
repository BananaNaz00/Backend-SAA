package controllers

import (
	"database/sql"
	"io"
	"myapp/db"
	"myapp/models"
	"net/http"
	"os"
	"path/filepath"
	"strconv"
	"time"

	"github.com/go-playground/validator/v10"
	"github.com/golang-jwt/jwt/v5"
	"github.com/labstack/echo/v5"
	"golang.org/x/crypto/bcrypt"
)

var validate = validator.New()

func DataUser(c *echo.Context) error {
	result, err := models.DataUser()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}
	return c.JSON(http.StatusOK, result)
}

func DataInvestor(c *echo.Context) error {
	result, err := models.GetInvestor()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}
	return c.JSON(http.StatusOK, result)
}

func DataPenanggungJawab(c *echo.Context) error {
	result, err := models.GetPenanggungJawab()
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}
	return c.JSON(http.StatusOK, result)
}

func Register(c *echo.Context) error {
	var input models.RegisterRequest
	temp := ""
	defaultStatus := 1

	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
	}

	if err := validate.Struct(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"message": "Validasi gagal",
			"error":   err.Error(),
		})
	}

	hashedPassword, err := bcrypt.GenerateFromPassword([]byte(input.Password), bcrypt.DefaultCost)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "gagal2"})
	}

	user := models.User{
		IdRole:   input.IdRole,
		Username: input.Username,
		Email:    input.Email,
		Password: string(hashedPassword),
	}

	con := db.CreateCon()
	sqlStatement := "INSERT INTO user (idRole, idStatusUser, username, email, nik, password, namaUser, noKontak, fotoKTP, createAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())"
	stmt, err := con.Prepare(sqlStatement)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "gagal3"})
	}
	_, err = stmt.Exec(user.IdRole, defaultStatus, user.Username, user.Email, temp, string(hashedPassword), temp, temp, temp)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "Register Berhasil!!!",
		"user": map[string]interface{}{
			"idRole":   user.IdRole,
			"username": user.Username,
			"email":    user.Email},
	})
}

func Login(c *echo.Context) error {
	var input models.Login

	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": err.Error()})
	}

	if err := validate.Struct(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"message": "Validasi gagal",
			"error":   err.Error(),
		})
	}

	con := db.CreateCon()

	var (
		idUser       int
		idRole       int
		idStatusUser int
		namaUser     sql.NullString
		username     string
		hashedPass   string
	)

	err := con.QueryRow(
		"SELECT idUser, idRole, idStatusUser, namaUser, username, password FROM user WHERE username = ? AND deleteAt IS NULL",
		input.Username,
	).Scan(&idUser, &idRole, &idStatusUser, &namaUser, &username, &hashedPass)

	if err == sql.ErrNoRows {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"message": "Username tidak terdaftar atau akun sudah dihapus",
		})
	}
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": err.Error(),
		})
	}

	// Tolak login jika akun tidak aktif (pastikan 1 sesuai ID status aktif di tabel status user)
	if idStatusUser != 1 {
		return c.JSON(http.StatusForbidden, map[string]string{
			"message": "Akun tidak aktif, silakan hubungi admin",
		})
	}

	// Check Password
	errMatchPassword := bcrypt.CompareHashAndPassword([]byte(hashedPass), []byte(input.Password))
	if errMatchPassword != nil {
		return c.JSON(http.StatusUnauthorized, map[string]string{
			"message": "Password salah",
		})
	}

	nama := ""
	if namaUser.Valid {
		nama = namaUser.String
	}

	// Create Token (menyertakan idRole untuk role-based access)
	token := jwt.NewWithClaims(jwt.SigningMethodHS256, jwt.MapClaims{
		"sub":    idUser,
		"idRole": idRole,
		"exp":    time.Now().Add(time.Hour * 72).Unix(),
	})

	tokenstring, err := token.SignedString([]byte(os.Getenv("jwt_secret_rahasia")))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "Gagal Membuat Token",
		})
	}

	return c.JSON(http.StatusOK, map[string]interface{}{
		"message": "Login Berhasil!!",
		"token":   tokenstring,
		"user": map[string]interface{}{
			"idUser":   idUser,
			"idRole":   idRole,
			"namaUser": nama,
			"username": username,
		},
	})
}

func UpdateProfile(c *echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": "ID tidak valid"})
	}
	nik := c.FormValue("nik")
	namaUser := c.FormValue("namaUser")
	noKontak := c.FormValue("noKontak")

	DataLama, err := models.GetUserById(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{"message": "User tidak ditemukan"})
	}

	fileFotoProfile, errFile := c.FormFile("fotoProfile")
	if errFile != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}

	fileFotoKtp, errFile := c.FormFile("fotoKTP")
	if errFile != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}

	// untuk membuat folder jika tidak ada
	uploadDirProfile := "Profile/"

	if _, err := os.Stat(uploadDirProfile); os.IsNotExist(err) {
		_ = os.Mkdir(uploadDirProfile, 0755)
	}
	uploadDir := "Foto Ktp User/"
	if _, err := os.Stat(uploadDir); os.IsNotExist(err) {
		_ = os.Mkdir(uploadDir, 0755)
	}

	var pathFotoProfile string
	var namaFotoProfile string

	var pathFotoKTP string
	var namaFotoKTP string

	if err == nil {
		src, err := fileFotoProfile.Open()
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"message": "Gagal Membuka File",
			})
		}

		ext := filepath.Ext(fileFotoProfile.Filename)

		namaFotoProfile = DataLama.Username + ext
		pathFotoProfile = filepath.Join(uploadDir, namaFotoProfile)

		dst, err := os.Create(pathFotoProfile)

		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"message": "Gagal Menyimpan File",
			})
		}
		if _, err = io.Copy(dst, src); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"message": "Gagal Menyalin File",
			})
		}

	} else {
		pathFotoProfile = DataLama.FotoProfile
	}

	if err == nil {
		src, err := fileFotoKtp.Open()
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"message": "Gagal Membuka File",
			})
		}
		defer src.Close()

		ext := filepath.Ext(fileFotoKtp.Filename)

		namaFotoKTP = DataLama.Username + ext
		pathFotoKTP = filepath.Join(uploadDir, namaFotoKTP)

		dst, err := os.Create(pathFotoKTP)

		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"message": "Gagal Menyimpan File",
			})
		}
		if _, err = io.Copy(dst, src); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"message": "Gagal Menyalin File",
			})
		}

	} else {
		pathFotoKTP = DataLama.FotoKTP
	}

	profile := models.Profile{
		Nik:         nik,
		NamaUser:    namaUser,
		NoKontak:    noKontak,
		FotoKTP:     namaFotoKTP,
		FotoProfile: pathFotoProfile,
	}
	result, err := models.EditProfile(id, profile)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "Gagal memperbarui ke database: " + err.Error(),
		})
	}
	return c.JSON(http.StatusOK, result)
}

func DeleteUser(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusInternalServerError, err.Error())
	}

	result, err := models.DeleteUser(id)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}
