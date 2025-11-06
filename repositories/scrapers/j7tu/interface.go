package j7tu

type ApiResponse struct {
  Code    int    `json:"code"`
  Message string `json:"message,omitempty"`
  Data    string `json:"data,omitempty"`
}

type ComicListingsResponse struct {
  Data []*ComicItem `json:"data"`
}

type ComicItem struct {
  ID               int64    `json:"id"`
  Author           string   `json:"author"`
  Title            string   `json:"title"`
  Intro            string   `json:"description,omitempty"`
  Content          string   `json:"content,omitempty"`
  Audio            string   `json:"video,omitempty"`
  Cover            string   `json:"thumb"`
  Tags             []string `json:"tags,omitempty"`
  RatingsCount     int64    `json:"vol,omitempty"`
  DownloadsCount   int64    `json:"download_count"`
  CollectionsCount int64    `json:"collection_number,omitempty"`
  LikesCount       int64    `json:"like_total,omitempty"`
  RepliesCount     int64    `json:"reply_counts,omitempty"`
  CommentsCount    int64    `json:"comment,omitempty"`
  ViewsCount       int64    `json:"views,omitempty"`
  AddDate          string   `json:"first_at,omitempty"`
  UpdateDate       string   `json:"latest_at,omitempty"`
}

type ChaptersListingsResponse struct {
  Data *ChaptersListingsData `json:"data"`
}

type ChaptersListingsData struct {
  Author string         `json:"author"`
  Title  string         `json:"title"`
  List   []*ChapterItem `json:"chapters"`
}

type ChapterItem struct {
  ID               int64    `json:"id"`
  SourceId         int64    `json:"series_id,omitempty"`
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

type CommentListingsResponse struct {
  Data []*CommentItem `json:"data"`
}

type CommentItem struct {
  ID            int64           `json:"id"`
  ReplyID       int64           `json:"reply_id"`
  Uid           int64           `json:"user_id"`
  Author        string          `json:"author"`
  Avatar        string          `json:"avatar"`
  Content       string          `json:"text,omitempty"`
  Images        []*CommentImage `json:"images,omitempty"`
  LikesCount    int64           `json:"likes"`
  DislikesCount int64           `json:"dislikes"`
  RepliesCount  int64           `json:"reply_count"`
  CommentsCount int64           `json:"comment,omitempty"`
  ViewsCount    int64           `json:"views,omitempty"`
  PublishedAt   string          `json:"created_at"`
}

type CommentImage struct {
  Url string `json:"image_path"`
}
