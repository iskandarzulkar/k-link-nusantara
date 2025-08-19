package model

type Alamat struct {
	Jalan     string `bson:"jalan" json:"jalan"`
	No        string `bson:"no" json:"no"`
	RT        string `bson:"rt" json:"rt"`
	RW        string `bson:"rw" json:"rw"`
	KodePos   string `bson:"kode_pos" json:"kode_pos"`
	Kelurahan string `bson:"kelurahan" json:"kelurahan"`
	Kecamatan string `bson:"kecamatan" json:"kecamatan"`
	Kota      string `bson:"kota" json:"kota"`
	Provinsi  string `bson:"provinsi" json:"provinsi"`
}
