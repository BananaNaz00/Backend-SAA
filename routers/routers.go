package routers

import (
	"myapp/controllers"

	"github.com/labstack/echo/v5"
	"github.com/labstack/echo/v5/middleware"
)

func Init() *echo.Echo {
	e := echo.New()

	e.Use(middleware.CORS("*"))

	//login dan register
	e.POST("auth/login", controllers.Login)
	e.POST("auth/register", controllers.Register)

	//protected := e.Group("/api")
	//e.Use(middlewares.RequiredAuth())

	//user
	e.GET("/user", controllers.DataUser)
	e.GET("/investor", controllers.DataInvestor)
	e.GET("/penanggungjawab", controllers.DataPenanggungJawab)
	e.PUT("/user/:id", controllers.UpdateProfile)
	e.PUT("/user/admin/:id", controllers.UpdateRequest)
	e.PUT("/user/password/:id", controllers.ChangePassword)
	e.DELETE("/user/:id", controllers.DeleteUser)

	e.Static("/profile", "Profile")
	e.Static("/ktp", "KTP")

	e.GET("/activitylog", controllers.GetActivityLog)
	e.POST("/activitylog", controllers.CreateActivityLog)

	e.GET("/aksesjalan", controllers.GetAksesJalan)
	e.GET("/akseslistrik", controllers.GetAksesListrik)
	e.GET("/alasanpenyesuaian", controllers.GetAlasanPenyesuaian)

	//blok lahan
	e.GET("/bloklahan", controllers.GetBlokLahan)
	//GetById
	e.POST("/bloklahan", controllers.CreateBlokLahan)
	e.PUT("/bloklahan/:id", controllers.UpdateBlokLahan)
	e.DELETE("/bloklahan/:id", controllers.DeleteBlokLahan)

	//dokumen kontrak
	e.GET("/dokumenkontrak", controllers.GetDokumenKontrak)
	e.GET("/dokumenkontrak/:id", controllers.GetDokumenKontrakByID)
	e.POST("/dokumenkontrak", controllers.CreateDokumenKontrak, middleware.BodyLimit(10*1024*1024))
	e.PUT("/dokumenkontrak/:id", controllers.UpdateDokumenKontrak)
	e.DELETE("/dokumenkontrak/:id", controllers.DeleteDokumenKontrak)
	e.Static("/files/dokumenkontrak", "Dokumen Kontrak")

	//fasilitas lahan
	e.GET("/fasilitaslahan", controllers.GetFasilitasLahan)
	//GetById
	e.POST("/fasilitaslahan", controllers.CreateFasilitasLahan)
	e.PUT("/fasilitaslahan/:id", controllers.UpdateFasilitasLahan)
	e.DELETE("/fasilitaslahan/:id", controllers.DeleteFasilitasLahan)

	//insiden
	e.GET("/insiden", controllers.GetInsiden)
	//GetById
	e.POST("/insiden", controllers.CreateInsiden)
	e.PUT("/insiden/:id", controllers.UpdateInsiden)
	e.DELETE("/insiden/:id", controllers.DeleteInsiden)

	//inspeksi alat
	e.GET("/inspeksialat", controllers.GetInspeksiAlat)
	//GetById
	e.POST("/inspeksialat", controllers.CreateInspeksiAlat)
	e.PUT("/inspeksialat/:id", controllers.UpdateInspeksiAlat)
	e.DELETE("/inspeksialat/:id", controllers.DeleteInspeksiAlat)

	//inventory
	e.GET("/inventory", controllers.GetInventory)
	//GetById
	e.POST("/inventory", controllers.CreateInventory)
	e.PUT("/inventory/:id", controllers.UpdateInventory)
	e.DELETE("/inventory/:id", controllers.DeleteInventory)

	//invetasi
	e.GET("/investasi", controllers.GetInvestasi)
	//getById
	e.POST("/investasi", controllers.CreateInvestasi)
	e.PUT("/investasi/:id", controllers.UpdateInvestasi)
	e.PUT("/investasi/verifikasi/:id", controllers.VerifikasiTransaksi)
	e.DELETE("/investasi/:id", controllers.DeleteInvestasi)
	e.POST("/investasi/buktitransfer/:id", controllers.UploadBuktiTransfer)

	e.Static("/buktitransfer", "Bukti Transfer")

	//investor detail
	e.GET("/investordetail", controllers.GetInvestorDetail)
	//getbyid
	e.POST("/investordetail", controllers.CreateInvestorDetail)
	e.PUT("/investordetail/:id", controllers.UpdateInvestorDetail)
	e.DELETE("/investordetail/:id", controllers.DeleteInvestorDetail)

	e.GET("/kategoriaktivitas", controllers.GetKategoriAktivitas)
	e.GET("/kategoriinventory", controllers.GetKategoriInventory)
	e.GET("/kategorikendala", controllers.GetKategoriKendala)

	//komoditas
	e.GET("/komoditas", controllers.GetKomoditas)
	//getbyid
	e.POST("/komoditas", controllers.CreateKomoditas)
	e.PUT("/komoditas/:id", controllers.UpdateKomoditas)
	e.DELETE("/komoditas/:id", controllers.DeleteKomoditas)

	//komoditas lahan
	e.GET("/komoditaslahan", controllers.GetKomoditasLahan)
	//getbyid
	e.POST("/komoditaslahan", controllers.CreateKomoditasLahan)
	e.PUT("/komoditaslahan/:id", controllers.UpdateKomoditasLahan)
	e.DELETE("/komoditaslahan/:id", controllers.DeleteKomoditasLahan)

	//kondisi lingkungan
	e.GET("/kondisilingkungan", controllers.GetKondisiLingkungan)
	//getbyid
	e.POST("/kondisilingkungan", controllers.CreateKondisiLingkungan)
	e.PUT("/kondisilingkungan/:id", controllers.UpdateKondisiLingkungan)
	e.DELETE("/kondisilingkungan/:id", controllers.DeleteKondisiLingkungan)

	e.GET("/kualitassinyal", controllers.GetKualitasSinyal)

	//lahan
	e.GET("/lahan", controllers.GetLahan)
	e.GET("/lahanavailable", controllers.GetLahanAvailable)
	e.POST("/lahan", controllers.CreateLahan)
	e.GET("/lahan/:id", controllers.GetLahanById)
	e.PUT("/lahan/:id", controllers.UpdateLahan)
	e.DELETE("/lahan/:id", controllers.DeleteLahan)
	e.POST("/lahan/fotolahan/:id", controllers.UploadFotoLahan)

	e.Static("/fotolahan", "Foto Lahan")

	//lahan status log
	e.GET("/lahanstatuslog", controllers.GetLahanStatusLog)
	e.POST("/lahanstatuslog", controllers.CreateLahanStatusLog)

	//opname material
	e.GET("/opnamematerial", controllers.GetOpnameMaterial)
	e.POST("/opnamematerial", controllers.CreateOpnameMaterial)
	e.PUT("/opnamematerial/:id", controllers.UpdateOpnameMaterial)
	e.DELETE("/opnamematerial/:id", controllers.DeleteOpnameMaterial)

	//Role
	e.GET("/role", controllers.DataRole)
	e.POST("/role", controllers.SimpanRole)
	e.PUT("/role", controllers.UpdateRole)
	e.DELETE("/role/:id", controllers.DeleteRole)

	//pemakaian material
	e.GET("/pemakaianmaterial", controllers.DataPemakaianMaterial)
	e.POST("/pemakaianmaterial", controllers.SimpanPemakaianMaterial)
	e.PUT("/pemakaianmaterial/:id", controllers.UpdatePemakaianMaterial)
	e.DELETE("/pemakaianmaterial/:id", controllers.DeletePemakaianMaterial)

	//tingkat Urgensi
	e.GET("/tingkaturgensi", controllers.DataTingkatUrgensi)

	//sumberAir
	e.GET("/sumberair", controllers.DataSumberAir)

	e.GET("/statususer", controllers.DataStatusUser)

	e.GET("/statuspenyelesaian", controllers.DataStatusPenyelesaian)

	e.GET("/statuslahan", controllers.DataStatusLahan)

	e.GET("/statusinvestasi", controllers.DataStatusInvestasi)

	e.GET("/statusalat", controllers.DataStatusAlat)

	e.GET("/satuan", controllers.DataSatuan)

	e.GET("/statuspembayaran", controllers.GetStatusPembayaran)
	//penerimaan barang
	e.GET("/penerimaanbarang", controllers.DataPenerimaanBarang)
	e.POST("/penerimaanbarang", controllers.SimpanPenerimaanBarang)
	e.PUT("/penerimaanbarang/:id", controllers.UpdatePenerimaanBarang)
	e.DELETE("/penerimaanbarang/:id", controllers.DeletePenerimaanBarang)

	e.GET("/siklustanam", controllers.DataSiklusTanam)
	return e
}
