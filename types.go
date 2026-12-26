package main

type Defaults struct {
	MusicDir   string   `json:"music_dir"`
	OrigFname  string   `json:"orig_fname"`
	MetaFname  string   `json:"meta_fname"`
	SngsFname  string   `json:"sngs_fname"`
	GrtnsList  int      `json:"grtns_list"`
	GrtnsCheck int      `json:"grtns_chck"`
	GrtnsMeta  int      `json:"grtns_meta"`
	MaxDepth   int      `json:"max_depth"`
	NotNrmlze  []string `json:"dont_normalize"`
}

type Metadata struct {
	Artwork     []byte
	ArtworkPath string `json:"artwork_path"`
	AlbumArtist string `json:"album_artist"`
	Artist      string `json:"artist"`
	Title       string `json:"title"`
	Album       string `json:"album"`
	TrackTotal  int    `json:"track_total"`
	TrackNumber int    `json:"track_number"`
	Year        int    `json:"year"`
}

type Pair struct {
	Search Metadata `json:"search"`
	Change Metadata `json:"change"`
}

type Tasks struct {
	Tasks []Pair `json:"tasks"`
}

type WorkerData struct {
	musicDir string
	tasks    *Tasks
}
