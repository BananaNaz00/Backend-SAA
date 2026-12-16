package models

import (
	"database/sql"
	"errors"
	"myapp/db"
	"net/http"
)

type Lahan struct {
	IdLahan           int             `json:"IdLahan"`
	IdAdmin           int             `json:"IdAdmin"`
	IdInvestor        int             `json:"IdInvestor"`
	IdPenanggungJawab int             `json:"IdPenanggungJawab"`
	IdStatusLahan     int             `json:"IdStatusLahan"`
	NamaLahan         string          `json:"NamaLahan"`
	Koordinat         string          `json:"Koordinat"`
	Kota              string          `json:"Kota"`
	Alamat            string          `json:"Alamat"`
	AreaPolygon       string          `json:"AreaPolygon"`
	DokumenSertifikat string          `json:"DokumenSertifikat"`
	LuasLahan         float64         `json:"LuasLahan"`
	NilaiLahan        float64         `json:"NilaiLahan"`
	CreateBy          string          `json:"CreateBy"`
	UpdateBy          string          `json:"UpdateBy"`
	Deskripsi         string          `json:"Deskripsi"`
	Komoditas         []komoditasItem `json:"Komoditas"`
}

type komoditasItem struct {
	Komoditas           string  `json:"Komoditas"`
	PersentaseKomoditas float64 `json:"PersentaseKomoditas"`
}

type InputLahan struct {
	IdAdmin           int             `json:"IdAdmin"`
	IdInvestor        int             `json:"IdInvestor"`
	IdPenanggungJawab int             `json:"IdPenanggungJawab"`
	IdStatusLahan     int             `json:"IdStatusLahan"`
	NamaLahan         string          `json:"NamaLahan"`
	Koordinat         string          `json:"Koordinat"`
	Kota              string          `json:"Kota"`
	Alamat            string          `json:"Alamat"`
	AreaPolygon       string          `json:"AreaPolygon"`
	DokumenSertifikat string          `json:"DokumenSertifikat"`
	LuasLahan         float64         `json:"LuasLahan"`
	NilaiLahan        float64         `json:"NilaiLahan"`
	CreateBy          string          `json:"CreateBy"`
	UpdateBy          string          `json:"UpdateBy"`
	Deskripsi         string          `json:"Deskripsi"`
	Komoditas         []komoditasItem `json:"Komoditas"`
}

type DetailLahan struct {
	IdLahan             int                 `json:"IdLahan"`
	IdAdmin             int                 `json:"IdAdmin"`
	IdInvestor          int                 `json:"IdInvestor"`
	IdPenanggungJawab   int                 `json:"IdPenanggungJawab"`
	NamaPenanggungJawab string              `json:"NamaPenanggungJawab"`
	IdStatusLahan       int                 `json:"IdStatusLahan"`
	NamaLahan           string              `json:"NamaLahan"`
	Koordinat           string              `json:"Koordinat"`
	Kota                string              `json:"Kota"`
	Alamat              string              `json:"Alamat"`
	AreaPolygon         string              `json:"AreaPolygon"`
	DokumenSertifikat   string              `json:"DokumenSertifikat"`
	LuasLahan           float64             `json:"LuasLahan"`
	NilaiLahan          float64             `json:"NilaiLahan"`
	CreateBy            string              `json:"CreateBy"`
	UpdateBy            string              `json:"UpdateBy"`
	Deskripsi           string              `json:"Deskripsi"`
	Komoditas           []komoditasItem     `json:"Komoditas"`
	KondisiLingkungan   []KondisiLingkungan `json:"KondisiLingkungan"`
}

func isValidInvestor(idUserInvestor int) (bool, error) {
	var exists int
	con := db.CreateCon()

	query := `
		SELECT COUNT(*)
		FROM user u
		JOIN investordetail id ON u.idUser = id.idUser
		WHERE u.idUser = ? AND u.idRole = 2 AND u.deleteAt IS NULL
	`
	err := con.QueryRow(query, idUserInvestor).Scan(&exists)
	if err != nil {
		return false, err
	}
	return exists > 0, nil
}

func getKomoditasByLahanId(idLahan int) ([]komoditasItem, error) {
	var list []komoditasItem
	con := db.CreateCon()

	sqlStatement := `SELECT k.namaKomoditas, kl.persentaseArea FROM komoditaslahan kl JOIN bloklahan bl ON kl.idBlokLahan = bl.idBlokLahan JOIN komoditas k ON kl.idKomoditas = k.idKomoditas WHERE bl.idLahan = ?`

	rows, err := con.Query(sqlStatement, idLahan)
	if err != nil {
		return list, err
	}

	for rows.Next() {
		var k komoditasItem
		if err := rows.Scan(&k.Komoditas, &k.PersentaseKomoditas); err != nil {
			return list, err
		}
		list = append(list, k)
	}
	if err := rows.Err(); err != nil {
		return list, err
	}

	return list, nil
}

func GetLahan() (Response, error) {
	var arrobj []Lahan
	var res Response

	con := db.CreateCon()

	sqlStatment := "SELECT idLahan, idAdmin, idInvestor, idPenanggungJawab, idStatusLahan, namaLahan, koordinat, kota, alamat, areaPolygon, dokumenSertifikat, luasLahan, nilaiLahan, createBy, updateBy, deskripsi FROM lahan WHERE deleteAt IS NULL"

	rows, err := con.Query(sqlStatment)
	if err != nil {
		return res, err
	}
	defer rows.Close()

	for rows.Next() {
		var obj Lahan                  // DIPERBAIKI: dipindah ke dalam loop agar data tiap baris tidak saling menimpa
		var investorNull sql.NullInt64 // DITAMBAHKAN: menampung idInvestor yang bisa bernilai NULL di DB

		err = rows.Scan(
			// DIPERBAIKI: scan ke &investorNull (bukan langsung ke &obj.IdInvestor yang bertipe int)
			&obj.IdLahan, &obj.IdAdmin, &investorNull, &obj.IdPenanggungJawab,
			&obj.IdStatusLahan, &obj.NamaLahan, &obj.Koordinat, &obj.Kota,
			&obj.Alamat, &obj.AreaPolygon, &obj.DokumenSertifikat, &obj.LuasLahan,
			&obj.NilaiLahan, &obj.CreateBy, &obj.UpdateBy, &obj.Deskripsi,
		)
		if err != nil {
			return res, err
		}

		// DITAMBAHKAN: konversi aman dari sql.NullInt64 ke int (0 jika NULL)
		if investorNull.Valid {
			obj.IdInvestor = int(investorNull.Int64)
		} else {
			obj.IdInvestor = 0
		}

		komoditasList, err := getKomoditasByLahanId(obj.IdLahan)
		if err == nil {
			obj.Komoditas = komoditasList
		}

		arrobj = append(arrobj, obj)
	}

	// DITAMBAHKAN: cek error iterasi rows
	if err := rows.Err(); err != nil {
		return res, err
	}

	res.Status = http.StatusOK
	res.Message = "success"
	res.Data = arrobj

	return res, nil
}
func GetLahanById(id int) (Lahan, error) {
	var obj Lahan
	var investorNull sql.NullInt64 // DITAMBAHKAN: menampung idInvestor yang bisa bernilai NULL di DB
	con := db.CreateCon()

	sqlStatement := "SELECT idLahan, idAdmin, idInvestor, idPenanggungJawab, idStatusLahan, namaLahan, koordinat, kota, alamat, areaPolygon, dokumenSertifikat, luasLahan, nilaiLahan, createBy, updateBy, deskripsi FROM lahan WHERE idLahan=?"

	// DIPERBAIKI: scan ke &investorNull agar tidak error saat idInvestor di DB bernilai NULL
	err := con.QueryRow(sqlStatement, id).Scan(
		&obj.IdLahan, &obj.IdAdmin, &investorNull, &obj.IdPenanggungJawab,
		&obj.IdStatusLahan, &obj.NamaLahan, &obj.Koordinat, &obj.Kota,
		&obj.Alamat, &obj.AreaPolygon, &obj.DokumenSertifikat, &obj.LuasLahan,
		&obj.NilaiLahan, &obj.CreateBy, &obj.UpdateBy, &obj.Deskripsi,
	)
	if err != nil {
		return obj, err
	}

	// DITAMBAHKAN: isi obj.IdInvestor jika valid, atau 0 jika NULL
	if investorNull.Valid {
		obj.IdInvestor = int(investorNull.Int64)
	} else {
		obj.IdInvestor = 0
	}

	komoditasList, err := getKomoditasByLahanId(obj.IdLahan)
	if err == nil {
		obj.Komoditas = komoditasList
	}

	return obj, nil
}

func CreateLahan(in InputLahan) (Response, error) {
	var res Response
	var investorNull sql.NullInt64 // DITAMBAHKAN: default Valid=false (akan tersimpan sebagai NULL di DB)

	// DIPERBAIKI: validasi investor hanya dijalankan jika IdInvestor diisi (> 0), sehingga buat lahan tanpa investor diperbolehkan
	if in.IdInvestor > 0 {
		valid, err := isValidInvestor(in.IdInvestor)
		if err != nil {
			return res, err
		}
		if !valid {
			return res, errors.New("IdInvestor tidak valid atau belum terdaftar sebagai investor detail")
		}
		investorNull = sql.NullInt64{Int64: int64(in.IdInvestor), Valid: true} // DITAMBAHKAN: set nilai investor jika valid
	}

	con := db.CreateCon()

	sqlStatement := `INSERT INTO lahan (idAdmin, idInvestor, idPenanggungJawab, idStatusLahan, namaLahan, koordinat, kota, alamat, areaPolygon, dokumenSertifikat, luasLahan, nilaiLahan, createBy, deskripsi, createAt) VALUES (?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, ?, NOW())`

	stmt, err := con.Prepare(sqlStatement)
	if err != nil {
		return res, err
	}
	defer stmt.Close() // DITAMBAHKAN: tutup prepared statement setelah selesai

	result, err := stmt.Exec(
		// DIPERBAIKI: kirim investorNull (NULL jika kosong/0, bukan in.IdInvestor mentah)
		in.IdAdmin, investorNull, in.IdPenanggungJawab, in.IdStatusLahan,
		in.NamaLahan, in.Koordinat, in.Kota, in.Alamat, in.AreaPolygon, in.DokumenSertifikat,
		in.LuasLahan, in.NilaiLahan, in.CreateBy, in.Deskripsi,
	)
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

func UpdateLahan(Id int, in InputLahan) (Response, error) {
	var res Response
	var investorNul sql.NullInt64

	if in.IdInvestor > 0 {
		valid, err := isValidInvestor(in.IdInvestor)
		if err != nil {
			return res, err
		}
		if !valid {
			return res, errors.New("IdInvestor tidak valid atau belum terdaftar sebagai investor detail")
		}
		investorNul = sql.NullInt64{Int64: int64(in.IdInvestor), Valid: true}
	}

	con := db.CreateCon()

	sqlStatement := "UPDATE lahan SET idAdmin=?, idInvestor=?, idPenanggungJawab=?, idStatusLahan=?, namaLahan=?, koordinat=?, kota=?, alamat=?, areaPolygon=?, dokumenSertifikat=?, luasLahan=?, nilaiLahan=?, updateBy=?, deskripsi=?, updateAt=NOW() WHERE idLahan=?"
	stmt, err := con.Prepare(sqlStatement)
	if err != nil {
		return res, err
	}

	result, err := stmt.Exec(in.IdAdmin, investorNul, in.IdPenanggungJawab, in.IdStatusLahan, in.NamaLahan, in.Koordinat, in.Kota, in.Alamat, in.AreaPolygon, in.DokumenSertifikat, in.LuasLahan, in.NilaiLahan, in.UpdateBy, in.Deskripsi, Id)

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

func DeleteLahan(id int) (Response, error) {
	var res Response

	con := db.CreateCon()

	sqlStatement := "UPDATE lahan SET deleteAt=NOW() WHERE idLahan=? AND deleteAt IS NULL"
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
