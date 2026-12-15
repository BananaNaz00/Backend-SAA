package models

import (
	"myapp/db"
	"net/http"
)

type SiklusTanam struct {
	IdSiklus         int     `json:"idSiklus"`
	IdKomoditasLahan int     `json:"idKomoditasLahan"`
	TanggalMulai     string  `json:"tanggalMulai"`
	TanggalSelesai   *string `json:"tanggalSelesai"`
}

type InputSiklusTanam struct {
	IdKomoditasLahan int     `json:"idKomoditasLahan"`
	TanggalMulai     string  `json:"tanggalMulai"`
	TanggalSelesai   *string `json:"tanggalSelesai"`
}

func DataSiklusTanam() (Response, error) {
	var obj SiklusTanam
	var arrobj []SiklusTanam
	var res Response

	con := db.CreateCon()

	sqlStatement := "SELECT idSiklus, idKomoditasLahan, tanggalMulai, tanggalSelesai FROM siklustanam WHERE deleteAt IS NULL"

	rows, err := con.Query(sqlStatement)
	if err != nil {
		return res, err
	}

	for rows.Next() {
		err := rows.Scan(&obj.IdSiklus, &obj.IdKomoditasLahan, &obj.TanggalMulai, &obj.TanggalSelesai)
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

func CreateSiklusTanam(in InputBlokLahan) (Response, error) {

	var res Response

	con := db.CreateCon()
	sqlStatement := "INSERT INTO bloklahan (idLahan, namaBlokLahan) VALUES (?, ?)"

	stmt, err := con.Prepare(sqlStatement)
	if err != nil {
		return res, err
	}

	result, err := stmt.Exec(in.IdLahan, in.NamaBlokLahan)
	if err != nil {
		return res, err
	}

	getIdLast, err := result.LastInsertId()

	if err != nil {
		return res, err
	}

	res.Status = http.StatusOK
	res.Message = "success"
	res.Data = map[string]int64{
		"getIdLast": getIdLast,
	}

	return res, nil
}
