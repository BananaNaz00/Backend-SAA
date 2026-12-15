package models

import (
	"myapp/db"
	"net/http"
)

type OpnameMaterial struct {
	IdOpnameMaterial    int     `json:"idOpnameMaterial"`
	IdInventory         int     `json:"idInventory"`
	IdAlasanPenyesuaian int     `json:"idAlasanPenyesuaian"`
	StokSistem          float64 `json:"stokSistem"`
	StokFisik           float64 `json:"stokFisik"`
	Catatan             string  `json:"catatan"`
	CreateAt            *string `json:"createAt"`
}

type InputOpnameMaterial struct {
	IdInventory         int     `json:"idInventory"`
	IdAlasanPenyesuaian int     `json:"idAlasanPenyesuaian"`
	StokSistem          float64 `json:"stokSistem"`
	StokFisik           float64 `json:"stokFisik"`
	Catatan             string  `json:"catatan"`
}

func GetOpnameMaterial() (Response, error) {
	var obj OpnameMaterial
	var arrobj []OpnameMaterial
	var res Response

	con := db.CreateCon()

	sqlStatment := "SELECT idOpname, idInventory, idAlasanPenyesuaian, stokSistem, stokFisik, catatan, createAt FROM opnamematerial"

	rows, err := con.Query(sqlStatment)
	if err != nil {
		return res, err
	}
	defer rows.Close()

	for rows.Next() {
		err = rows.Scan(&obj.IdOpnameMaterial, &obj.IdInventory, &obj.IdAlasanPenyesuaian, &obj.StokSistem, &obj.StokFisik, &obj.Catatan, &obj.CreateAt)
		if err != nil {
			return res, err
		}
		arrobj = append(arrobj, obj)
	}

	if err = rows.Err(); err != nil {
		return res, err
	}

	res.Status = http.StatusOK
	res.Message = "success"
	res.Data = arrobj

	return res, nil
}

func CreateOpnameMaterial(in InputOpnameMaterial) (Response, error) {
	var res Response

	con := db.CreateCon()

	tx, err := con.Begin()
	if err != nil {
		return res, err
	}
	defer tx.Rollback()

	var stokSistemSekarang float64
	err = tx.QueryRow("SELECT stokSistem FROM inventory WHERE idInventory = ?", in.IdInventory).Scan(&stokSistemSekarang)
	if err != nil {
		return res, err
	}

	insertSQL := "INSERT INTO opnamematerial (idInventory, idAlasanPenyesuaian, stokSistem, stokFisik, catatan, createAt) VALUES (?, ?, ?, ?, ?, NOW())"
	result, err := tx.Exec(insertSQL, in.IdInventory, in.IdAlasanPenyesuaian, stokSistemSekarang, in.StokFisik, in.Catatan)
	if err != nil {
		return res, err
	}

	getIdLast, err := result.LastInsertId()
	if err != nil {
		return res, err
	}

	updateInvSQL := "UPDATE inventory SET stokSistem = ? WHERE idInventory = ?"
	if _, err := tx.Exec(updateInvSQL, in.StokFisik, in.IdInventory); err != nil {
		return res, err
	}

	if err := tx.Commit(); err != nil {
		return res, err
	}

	res.Status = http.StatusOK
	res.Message = "success"
	res.Data = map[string]int64{
		"getIdLast": getIdLast,
	}

	return res, nil
}

func UpdateOpnameMaterial(id int, in InputOpnameMaterial) (Response, error) {
	var res Response

	con := db.CreateCon()

	sqlStatement := "UPDATE opnamematerial SET idInventory=?, idAlasanPenyesuaian=?, stokSistem=?, stokFisik=?, catatan=?, updateAt=NOW() WHERE idOpname=?"
	stmt, err := con.Prepare(sqlStatement)
	if err != nil {
		return res, err
	}
	defer stmt.Close()

	result, err := stmt.Exec(in.IdInventory, in.IdAlasanPenyesuaian, in.StokSistem, in.StokFisik, in.Catatan, id)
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

func DeleteOpnameMaterial(id int) (Response, error) {
	var res Response

	con := db.CreateCon()

	sqlStatement := "DELETE FROM opnamematerial WHERE idOpname=?"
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
