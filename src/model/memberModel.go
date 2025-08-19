package model

import "go.mongodb.org/mongo-driver/bson/primitive"

type Member struct {
	ID             primitive.ObjectID `bson:"_id,omitempty" json:"id,omitempty"`
	NamaMember     string             `bson:"nama_member" json:"nama_member"`
	NoKTP          string             `bson:"no_ktp" json:"no_ktp"`
	TTL            string             `bson:"ttl" json:"ttl"`
	NoHandphone    string             `bson:"no_handphone" json:"no_handphone"`
	Email          string             `bson:"email" json:"email"`
	Alamat         Alamat             `bson:"alamat" json:"alamat"`
	Bank           Bank               `bson:"bank" json:"bank"`
	IDMemberRef    string             `bson:"id_member_ref" json:"id_member_ref"`
	NamaMemberRef  string             `bson:"nama_member_ref" json:"nama_member_ref"`
	StatusAktivasi Aktivasi           `bson:"status_aktivasi" json:"status_aktivasi"`
}
