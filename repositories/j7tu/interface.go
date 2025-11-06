package j7tu

type ComicData struct {
  Chapters []*ComicChapter `json:"chapters"`
}

type ComicChapter struct {
  ID          int64    `json:"id"`
  Author      string   `json:"author"`
  Title       string   `json:"title"`
  Tags        []string `json:"tags"`
  PhotosCount int      `json:"photos_count"`
}
