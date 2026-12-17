package models

import (
	"myapp/db"
	"net/http"
)

type StatusPembayaran struct {
	IdStatusPembayaran   int    `json:"idStatusPembayaran"`
	NamaStatusPembayaran string `json:"namaStatusPembayaran"`
}

func GetStatusPembayaran() (Response, error) {
	var obj StatusPembayaran
	var arrobj []StatusPembayaran
	var res Response

	con := db.CreateCon()

	sqlStatment := "SELECT idStatusPembayaran, namaStatusPembayaran FROM statuspembayaran"

	rows, err := con.Query(sqlStatment)
	if err != nil {
		return res, err
	}
	defer rows.Close()

	for rows.Next() {
		err = rows.Scan(&obj.IdStatusPembayaran, &obj.NamaStatusPembayaran)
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
