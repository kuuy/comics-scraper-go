package comics

type ApiResponse struct {
  Code    int    `json:"code"`
  Message string `json:"message,omitempty"`
  Data    string `json:"data,omitempty"`
}

type ChapterDetailResponse struct {
  Data *ChapterItem `json:"data"`
}

type ChapterItem struct {
  ID               int64    `json:"id"`
  ChapterId        int64    `json:"series_id,omitempty"`
  Author           string   `json:"author,omitempty"`
  Title            string   `json:"title"`
  Intro            string   `json:"description,omitempty"`
  Content          string   `json:"content,omitempty"`
  Cover            string   `json:"thumb"`
  Tags             []string `json:"tags,omitempty"`
  RatingsCount     int64    `json:"vol,omitempty"`
  DownloadsCount   int64    `json:"download_count"`
  CollectionsCount int64    `json:"collection_number"`
  LikesCount       int64    `json:"like_number"`
  RepliesCount     int64    `json:"reply_counts"`
  CommentsCount    int64    `json:"comment,omitempty"`
  ViewsCount       int64    `json:"views,omitempty"`
  PublishedAt      string   `json:"published_at"`
}
