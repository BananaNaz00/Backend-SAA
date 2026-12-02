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

type GetSiklusTanam struct {
	TanggalMulai   string  `json:"tanggalMulai"`
	TanggalSelesai *string `json:"tanggalSelesai"`
}

func DataSiklusTanam() (Response, error) {
	var obj GetSiklusTanam
	var arrobj []GetSiklusTanam
	var res Response

	con := db.CreateCon()

	sqlStatement := "SELECT tanggalMulai, tanggalSelesai FROM siklustanam WHERE deleteAt IS NULL"

	rows, err := con.Query(sqlStatement)
	if err != nil {
		return res, err
	}

	for rows.Next() {
		err := rows.Scan(&obj.TanggalMulai, &obj.TanggalSelesai)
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
