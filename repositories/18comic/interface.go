package _8comic

type ComicData struct {
  Chapters []*ComicChapter `json:"chapters"`
}

type ComicChapter struct {
  ID    int64  `json:"id"`
  Title string `json:"title"`
  Count int    `json:"count"`
}
