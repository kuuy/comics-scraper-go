package comics

type ProcessPayload struct {
  SourceId  int64 `json:"source_id"`
  ChapterId int64 `json:"chapter_id"`
}
