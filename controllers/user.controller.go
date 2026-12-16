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
		NamaUser: input.NamaUser,
		Password: string(hashedPassword),
	}

	con := db.CreateCon()
	sqlStatement := "INSERT INTO user (idRole, idStatusUser, username, email, nik, password, namaUser, noKontak, fotoKTP, createAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())"
	stmt, err := con.Prepare(sqlStatement)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{"message": "gagal3"})
	}
	_, err = stmt.Exec(user.IdRole, defaultStatus, user.Username, user.Email, temp, string(hashedPassword), user.NamaUser, temp, temp)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}

	return c.JSON(http.StatusCreated, map[string]interface{}{
		"message": "Register Berhasil!!!",
		"user": map[string]interface{}{
			"idRole":   user.IdRole,
			"username": user.Username,
			"namaUser": user.NamaUser,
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
			"message": "ID tidak valid",
		})
	}

	nik := c.FormValue("nik")
	namaUser := c.FormValue("namaUser")
	noKontak := c.FormValue("noKontak")

	dataLama, err := models.GetUserById(id)
	if err != nil {
		return c.JSON(http.StatusNotFound, map[string]string{
			"message": "User tidak ditemukan",
		})
	}

	uploadDirProfile := "Profile"
	if err := os.MkdirAll(uploadDirProfile, 0755); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "Gagal membuat folder Profile",
		})
	}

	uploadDirKTP := "KTP"
	if err := os.MkdirAll(uploadDirKTP, 0755); err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "Gagal membuat folder Foto KTP",
		})
	}

	pathFotoProfile := dataLama.FotoProfile
	fileFotoProfile, errFileProfile := c.FormFile("fotoProfile")
	if errFileProfile == nil && fileFotoProfile != nil {
		src, err := fileFotoProfile.Open()
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"message": "Gagal membuka file foto profil",
			})
		}

		ext := filepath.Ext(fileFotoProfile.Filename)
		namaFotoProfile := dataLama.Username + "_profile" + ext
		pathFotoProfile = filepath.Join(uploadDirProfile, namaFotoProfile)

		dst, err := os.Create(pathFotoProfile)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"message": "Gagal menyimpan file foto profil",
			})
		}
		defer dst.Close()

		if _, err := io.Copy(dst, src); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"message": "Gagal menyalin file foto profil",
			})
		}
	}

	pathFotoKTP := dataLama.FotoKTP
	fileFotoKTP, errFileKTP := c.FormFile("fotoKTP")
	if errFileKTP == nil && fileFotoKTP != nil {
		src, err := fileFotoKTP.Open()
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"message": "Gagal membuka file foto KTP",
			})
		}
		defer src.Close()

		ext := filepath.Ext(fileFotoKTP.Filename)
		namaFotoKTP := dataLama.Username + "_ktp" + ext
		pathFotoKTP = filepath.Join(uploadDirKTP, namaFotoKTP)

		dst, err := os.Create(pathFotoKTP)
		if err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"message": "Gagal menyimpan file foto KTP",
			})
		}
		defer dst.Close()

		if _, err := io.Copy(dst, src); err != nil {
			return c.JSON(http.StatusInternalServerError, map[string]string{
				"message": "Gagal menyalin file foto KTP",
			})
		}
	}

	profile := models.Profile{
		Nik:         nik,
		NamaUser:    namaUser,
		NoKontak:    noKontak,
		FotoProfile: pathFotoProfile,
		FotoKTP:     pathFotoKTP,
	}

	result, err := models.EditProfile(id, profile)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{
			"message": "Gagal memperbarui ke database: " + err.Error(),
		})
	}

	return c.JSON(http.StatusOK, result)
}

func UpdateRequest(c *echo.Context) error {
	id, err := strconv.Atoi(c.Param("id"))
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": err.Error()})
	}

	var req models.AdminUpdateRequest
	if err := c.Bind(&req); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": err.Error(),
		})
	}

	result, err := models.UpdateRequest(id, req)
	if err != nil {
		return c.JSON(http.StatusInternalServerError, map[string]string{"message": err.Error()})
	}

	return c.JSON(http.StatusOK, result)
}

func ChangePassword(c *echo.Context) error {
	idStr := c.Param("id")
	id, err := strconv.Atoi(idStr)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": "ID tidak valid",
		})
	}

	var input models.ChangePasswordRequest
	if err := c.Bind(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": "Format data tidak valid: " + err.Error(),
		})
	}

	if err := validate.Struct(&input); err != nil {
		return c.JSON(http.StatusBadRequest, map[string]interface{}{
			"message": "Validasi gagal",
			"error":   err.Error(),
		})
	}

	result, err := models.ChangePassword(id, input)
	if err != nil {
		return c.JSON(http.StatusBadRequest, map[string]string{
			"message": err.Error(),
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
