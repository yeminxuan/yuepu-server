package dao

import (
	"encoding/json"
	"music-8-pu-server/internal/model/req"
	"music-8-pu-server/pkg/db"
)

func Fingerings(username string) ([]req.Fingering, error) {
	rows, err := db.DB.Query("SELECT chord_name,frets,base_fret FROM fingering WHERE username=? ORDER BY chord_name", username)
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := []req.Fingering{}
	for rows.Next() {
		var f req.Fingering
		var data []byte
		if err = rows.Scan(&f.Name, &data, &f.BaseFret); err != nil {
			return nil, err
		}
		if err = json.Unmarshal(data, &f.Frets); err != nil {
			return nil, err
		}
		result = append(result, f)
	}
	return result, rows.Err()
}
func SaveFingering(username string, f req.Fingering) error {
	data, err := json.Marshal(f.Frets)
	if err != nil {
		return err
	}
	_, err = db.DB.Exec(`INSERT INTO fingering(username,chord_name,frets,base_fret) VALUES(?,?,?,?)
 ON DUPLICATE KEY UPDATE frets=?,base_fret=?`, username, f.Name, string(data), f.BaseFret, string(data), f.BaseFret)
	return err
}
