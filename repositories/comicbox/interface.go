package comicbox

type ComicData struct {
  Chapters []*ComicChapter `json:"chapters"`
}

type ComicChapter struct {
  ID     int64    `json:"id"`
  Title  string   `json:"title"`
  Photos []string `json:"photos"`
}
