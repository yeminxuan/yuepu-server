package req

type Fingering struct {
	Name     string `json:"name" db:"chord_name" binding:"required,max=64"`
	Frets    []int  `json:"frets" binding:"required,len=6,dive,min=-1,max=24"`
	BaseFret int    `json:"baseFret" db:"base_fret" binding:"required,min=1,max=21"`
}
