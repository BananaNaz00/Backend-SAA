package models

import (
	"myapp/db"
	"net/http"
)

type User struct {
	IdUser       int    `json:"idUser"`
	IdRole       int    `json:"idRole"`
	IdStatusUser int    `json:"idStatusUser"`
	Username     string `json:"username"`
	Email        string `json:"email"`
	Nik          string `json:"nik"`
	Password     string `json:"password"`
	FotoProfile  string `json:"fotoProfile"`
	NamaUser     string `json:"namaUser"`
	NoKontak     string `json:"noKontak"`
	FotoKTP      string `json:"fotoKTP"`
}

type RegisterRequest struct {
	IdRole   int    `json:"IdRole" validate:"required"`
	Username string `json:"username" validate:"required"`
	Email    string `json:"email" validate:"required"`
	Password string `json:"password" validate:"required,min=8"`
}

type Login struct {
	IdUser   int    `json:"idUser"`
	IdRole   int    `json:"idRole"`
	Username string `json:"username" validate:"required"`
	Password string `json:"password" validate:"required,min=8"`
	namaUser string `json:"namaUser"`
}

type Profile struct {
	Nik         string `json:"nik"`
	FotoProfile string `json:"fotoProfile"`
	NamaUser    string `json:"namaUser"`
	NoKontak    string `json:"noKontak"`
	FotoKTP     string `json:"fotoKTP"`
}

type InvestorWithDetail struct {
	IdUser              int    `json:"idUser"`
	IdStatusUser        int    `json:"idStatusUser"`
	IdInvestor          int    `json:"idInvestor"`
	Username            string `json:"username"`
	Email               string `json:"email"`
	Nik                 string `json:"nik"`
	NamaUser            string `json:"namaUser"`
	FotoProfile         string `json:"fotoProfile"`
	NoKontak            string `json:"noKontak"`
	FotoKTP             string `json:"fotoKTP"`
	NamaBank            string `json:"namaBank"`
	NomorRekening       string `json:"nomorRekening"`
	NamaPemilikRekening string `json:"namaPemilikRekening"`
	IdentitasLegalPDF   string `json:"identitasLegalPDF"`
	Npwp                string `json:"npwp"`
}

func DataUser() (Response, error) {
	var obj User
	var arrobj []User
	var res Response

	con := db.CreateCon()

	sqlStatment := `SELECT idUser, idRole, idStatusUser, username, email,
    COALESCE(nik, ''), COALESCE(namaUser, ''), COALESCE(fotoProfile, ''),
    COALESCE(noKontak, ''), COALESCE(fotoKTP, '')
    FROM user WHERE deleteAt IS NULL`
	rows, err := con.Query(sqlStatment)
	if err != nil {
		return res, err
	}
	defer rows.Close()

	for rows.Next() {
		err = rows.Scan(&obj.IdUser, &obj.IdRole, &obj.IdStatusUser, &obj.Username, &obj.Email, &obj.Nik, &obj.NamaUser, &obj.FotoProfile, &obj.NoKontak, &obj.FotoKTP)
		if err != nil {
			return res, err
		}
		arrobj = append(arrobj, obj)
	}

	res.Status = http.StatusOK
	res.Message = "success"
	res.Data = arrobj

	return res, nil
}

func GetUserById(id int) (User, error) {
	var obj User
	con := db.CreateCon()

	sqlStatement := `SELECT idRole, idStatusUser, username, email,
    COALESCE(nik, ''), password, COALESCE(namaUser, ''),
    COALESCE(fotoProfile, ''), COALESCE(noKontak, ''), COALESCE(fotoKTP, '')
    FROM user WHERE idUser=? AND deleteAt IS NULL`

	err := con.QueryRow(sqlStatement, id).Scan(&obj.IdRole, &obj.IdStatusUser, &obj.Username, &obj.Email, &obj.Nik, &obj.Password, &obj.NamaUser, &obj.FotoProfile, &obj.NoKontak, &obj.FotoKTP)

	if err != nil {
		return obj, err
	}

	return obj, nil
}

func GetInvestor() (Response, error) {
	var obj InvestorWithDetail
	var arrobj []InvestorWithDetail
	var res Response

	con := db.CreateCon()

	sqlStatment := `SELECT u.idUser, u.idStatusUser, id.idInvestor, u.username, u.email,
    COALESCE(u.nik, ''), COALESCE(u.namaUser, ''), COALESCE(u.fotoProfile, ''),
    COALESCE(u.noKontak, ''), COALESCE(u.fotoKTP, ''),
    COALESCE(id.namaBank, ''), COALESCE(id.nomorRekening, ''),
    COALESCE(id.namaPemilikRekening, ''), COALESCE(id.identitasLegalPDF, ''),
    COALESCE(id.npwp, '')
    FROM user u JOIN investordetail id ON id.idUser = u.idUser
    WHERE u.idRole = 2 AND u.deleteAt IS NULL`

	rows, err := con.Query(sqlStatment)
	if err != nil {
		return res, err
	}

	for rows.Next() {
		err = rows.Scan(&obj.IdUser, &obj.IdStatusUser, &obj.IdInvestor, &obj.Username, &obj.Email, &obj.Nik, &obj.NamaUser, &obj.FotoProfile, &obj.NoKontak, &obj.FotoKTP, &obj.NamaBank, &obj.NomorRekening, &obj.NamaPemilikRekening, &obj.IdentitasLegalPDF, &obj.Npwp)
		if err != nil {
			return res, err
		}
		arrobj = append(arrobj, obj)
	}

	res.Status = http.StatusOK
	res.Message = "success"
	res.Data = arrobj

	return res, nil
}

func GetPenanggungJawab() (Response, error) {
	var obj User
	var arrobj []User
	var res Response

	con := db.CreateCon()

	sqlStatment := `SELECT idUser, idStatusUser, username, email,
    COALESCE(nik, ''), COALESCE(namaUser, ''), COALESCE(fotoProfile, ''),
    COALESCE(noKontak, ''), COALESCE(fotoKTP, '')
    FROM user WHERE idRole=3 AND deleteAt IS NULL`

	rows, err := con.Query(sqlStatment)
	if err != nil {
		return res, err
	}

	for rows.Next() {
		err = rows.Scan(&obj.IdUser, &obj.IdStatusUser, &obj.Username, &obj.Email, &obj.Nik, &obj.NamaUser, &obj.FotoProfile, &obj.NoKontak, &obj.FotoKTP)
		if err != nil {
			return res, err
		}
		arrobj = append(arrobj, obj)
	}

	res.Status = http.StatusOK
	res.Message = "success"
	res.Data = arrobj

	return res, nil
}

func EditProfile(id int, in Profile) (Response, error) {
	var res Response

	con := db.CreateCon()

	sqlStatement := "UPDATE user SET nik=?, namaUser=?, fotoProfile=?, noKontak=?, fotoKTP=?, updateAt=NOW() WHERE idUser=?"
	stmt, err := con.Prepare(sqlStatement)

	if err != nil {
		return res, err
	}

	result, err := stmt.Exec(in.Nik, in.NamaUser, in.FotoProfile, in.NoKontak, in.FotoKTP, id)

	if err != nil {
		return res, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return res, err
	}

	res.Status = http.StatusOK
	res.Message = "success"
	res.Data = map[string]int64{
		"rows": rowsAffected,
	}

	return res, nil
}

func DeleteUser(id int) (Response, error) {
	var res Response

	con := db.CreateCon()

	sqlStatement := "UPDATE user SET deleteAt=NOW() WHERE idUser=? AND deleteAt IS NULL"
	stmt, err := con.Prepare(sqlStatement)
	if err != nil {
		return res, err
	}

	result, err := stmt.Exec(id)
	if err != nil {
		return res, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		return res, err
	}

	res.Status = http.StatusOK
	res.Message = "success"
	res.Data = map[string]int64{
		"rows": rowsAffected,
	}

	return res, nil
}
