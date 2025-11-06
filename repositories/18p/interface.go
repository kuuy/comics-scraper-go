package _8p

type ComicData struct {
  Chapters []*ComicChapter `json:"chapters"`
}

type ComicChapter struct {
  ID     int64    `json:"id"`
  Count  int      `json:"count"`
  Title  string   `json:"title"`
  Photos []string `json:"photos"`
}
