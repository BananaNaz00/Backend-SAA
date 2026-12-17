package models

import (
	"database/sql"
	"errors"
	"myapp/db"
	"net/http"
)

type Investasi struct {
	IdInvestasi        int     `json:"idInvestasi"`
	IdStatusInvestasi  int     `json:"idStatusInvestasi"`
	IdLahan            int     `json:"idLahan"`
	IdInvestor         int     `json:"idInvestor"`
	IdStatusPembayaran int     `json:"idStatusPembayaran"`
	Nominal            float64 `json:"nominal"`
	MetodePembayaran   string  `json:"metodePembayaran"`
	BuktiPembayaran    string  `json:"buktiPembayaran"`
	TanggalInvestasi   string  `json:"tanggalInvestasi"`
}

type InputInvestasi struct {
	IdStatusInvestasi int     `json:"idStatusInvestasi"`
	IdLahan           int     `json:"idLahan"`
	IdInvestor        int     `json:"idInvestor"`
	Nominal           float64 `json:"nominal"`
	MetodePembayaran  string  `json:"metodePembayaran"`
	BuktiPembayaran   string  `json:"buktiPembayaran"`
	TanggalInvestasi  string  `json:"tanggalInvestasi"`
}

type UploadTransaksi struct {
	BuktiPembayaran string `json:"buktiPembayaran"`
}

type Verifikasi struct {
	IdStatusPembayaran int `json:"idStatusPembayaran"`
}

func GetInvestasi() (Response, error) {
	var obj Investasi
	var arrobj []Investasi
	var res Response

	con := db.CreateCon()
	sqlStatement := "SELECT idInvest, idStatusInvestasi, idLahan, idInvestor, idStatusPembayaran, nominal, metodePembayaran, buktiPembayaran, tanggalInvestasi FROM investasi WHERE deleteAt IS NULL"

	rows, err := con.Query(sqlStatement)
	if err != nil {
		return res, err
	}
	defer rows.Close()

	for rows.Next() {
		err = rows.Scan(&obj.IdInvestasi, &obj.IdStatusInvestasi, &obj.IdLahan, &obj.IdInvestor, &obj.IdStatusPembayaran, &obj.Nominal, &obj.MetodePembayaran, &obj.BuktiPembayaran, &obj.TanggalInvestasi)
		if err != nil {
			return res, err
		}
		arrobj = append(arrobj, obj)
	}

	if err := rows.Err(); err != nil {
		return res, err
	}

	res.Status = http.StatusOK
	res.Message = "success"
	res.Data = arrobj

	return res, nil
}

func CreateInvestasi(in InputInvestasi) (Response, error) {
	var res Response

	if in.IdLahan <= 0 {
		return res, errors.New("idLahan tidak valid")
	}
	if in.IdInvestor <= 0 {
		return res, errors.New("idInvestor tidak valid")
	}

	con := db.CreateCon()

	var currentInvestor sql.NullInt64
	checkStatement := "SELECT idInvestor FROM lahan WHERE idLahan = ? AND deleteAt IS NULL"
	checkStmt, err := con.Prepare(checkStatement)
	if err != nil {
		return res, err
	}
	defer checkStmt.Close()

	err = checkStmt.QueryRow(in.IdLahan).Scan(&currentInvestor)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return res, errors.New("data lahan tidak ditemukan")
		}
		return res, err
	}

	if currentInvestor.Valid && currentInvestor.Int64 != 0 && currentInvestor.Int64 != int64(in.IdInvestor) {
		return res, errors.New("lahan sudah memiliki investor lain")
	}

	var otherInvestorCount int
	otherStatement := "SELECT COUNT(*) FROM investasi WHERE idLahan = ? AND idInvestor != ? AND deleteAt IS NULL"
	otherStmt, err := con.Prepare(otherStatement)
	if err != nil {
		return res, err
	}
	defer otherStmt.Close()

	err = otherStmt.QueryRow(in.IdLahan, in.IdInvestor).Scan(&otherInvestorCount)
	if err != nil {
		return res, err
	}
	if otherInvestorCount > 0 {
		return res, errors.New("lahan sudah memiliki investor lain pada data investasi")
	}

	sqlStatement := "INSERT INTO investasi (idStatusInvestasi, idLahan, idInvestor, idStatusPembayaran, nominal, metodePembayaran, buktiPembayaran, tanggalInvestasi, createAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?, NOW())"

	stmt, err := con.Prepare(sqlStatement)
	if err != nil {
		return res, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(in.IdStatusInvestasi, in.IdLahan, in.IdInvestor, 2, in.Nominal, in.MetodePembayaran, in.BuktiPembayaran, in.TanggalInvestasi)
	if err != nil {
		return res, err
	}

	getIdLast, err := result.LastInsertId()
	if err != nil {
		return res, err
	}

	updateLahanStatement := "UPDATE lahan SET idInvestor = ?, updateAt = NOW() WHERE idLahan = ? AND deleteAt IS NULL"
	updateStmt, err := con.Prepare(updateLahanStatement)
	if err != nil {
		return res, err
	}
	defer updateStmt.Close()

	if _, err := updateStmt.Exec(in.IdInvestor, in.IdLahan); err != nil {
		return res, err
	}

	res.Status = http.StatusOK
	res.Message = "success"
	res.Data = map[string]int64{
		"getIdLast": getIdLast,
	}

	return res, nil
}

func UpdateInvestasi(Id int, in InputInvestasi) (Response, error) {
	var res Response

	con := db.CreateCon()

	sqlStatement := "UPDATE investasi SET idStatusInvestasi=?, idLahan=?, idInvestor=?, nominal=?, metodePembayaran=?, buktiPembayaran=?, tanggalInvestasi=?, updateAt=NOW() WHERE idInvest=?"
	stmt, err := con.Prepare(sqlStatement)
	if err != nil {
		return res, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(in.IdStatusInvestasi, in.IdLahan, in.IdInvestor, in.Nominal, in.MetodePembayaran, in.BuktiPembayaran, in.TanggalInvestasi, Id)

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

func VerifikasiTransaksi(id int, in Verifikasi) (Response, error) {
	var res Response

	con := db.CreateCon()

	sqlStatement := "UPDATE investasi SET idStatusPembayaran=?, updateAt=NOW() WHERE idInvest=?"
	stmt, err := con.Prepare(sqlStatement)
	if err != nil {
		return res, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(in.IdStatusPembayaran, id)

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

func GetStatusPembayaranIDByNama(namaStatus string) (int, error) {
	con := db.CreateCon()
	var idStatus int

	sqlStatement := "SELECT idStatusPembayaran FROM statuspembayaran WHERE LOWER(namaStatusPembayaran) = LOWER(?) LIMIT 1"
	stmt, err := con.Prepare(sqlStatement)
	if err != nil {
		return 0, err
	}
	defer stmt.Close()

	err = stmt.QueryRow(namaStatus).Scan(&idStatus)
	if err != nil {
		return 0, err
	}

	return idStatus, nil
}

func GetBuktiTransferLama(idInvest int) (string, error) {
	con := db.CreateCon()
	var bukti sql.NullString

	sqlStatement := "SELECT buktiPembayaran FROM investasi WHERE idInvest = ? AND deleteAt IS NULL"
	stmt, err := con.Prepare(sqlStatement)
	if err != nil {
		return "", err
	}
	defer stmt.Close()

	err = stmt.QueryRow(idInvest).Scan(&bukti)
	if err != nil {
		return "", err
	}

	if !bukti.Valid {
		return "", nil
	}

	return bukti.String, nil
}

func UploadBuktiTransfer(idInvest int, namaFile string) (Response, error) {
	var res Response

	if idInvest <= 0 {
		res.Status = http.StatusBadRequest
		return res, errors.New("idInvest tidak valid")
	}

	namaStatus := "Menunggu Verifikasi"
	idStatusMenunggu, err := GetStatusPembayaranIDByNama(namaStatus)
	if err != nil {
		res.Status = http.StatusInternalServerError
		return res, errors.New("status pembayaran 'Menunggu Verifikasi' tidak ditemukan")
	}

	con := db.CreateCon()

	sqlStatement := "UPDATE investasi SET buktiPembayaran=?, idStatusPembayaran=?, updateAt = NOW() WHERE idInvest = ? AND deleteAt IS NULL"

	stmt, err := con.Prepare(sqlStatement)
	if err != nil {
		res.Status = http.StatusInternalServerError
		return res, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(namaFile, idStatusMenunggu, idInvest)
	if err != nil {
		res.Status = http.StatusInternalServerError
		return res, err
	}

	rowsAffected, err := result.RowsAffected()
	if err != nil {
		res.Status = http.StatusInternalServerError
		return res, err
	}
	if rowsAffected == 0 {
		res.Status = http.StatusNotFound
		return res, errors.New("data investasi tidak ditemukan")
	}

	res.Status = http.StatusOK
	res.Message = "success"
	res.Data = map[string]interface{}{
		"idInvest":           idInvest,
		"buktiPembayaran":    namaFile,
		"idStatusPembayaran": idStatusMenunggu,
		"statusPembayaran":   namaStatus,
		"rows":               rowsAffected,
	}

	return res, nil
}

func DeleteInvestasi(id int) (Response, error) {
	var res Response

	con := db.CreateCon()

	sqlStatement := "UPDATE investasi SET deleteAt=NOW() WHERE idInvest=? AND deleteAt IS NULL"
	stmt, err := con.Prepare(sqlStatement)
	if err != nil {
		return res, err
	}
	defer stmt.Close()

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
