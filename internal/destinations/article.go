package destinations

// Article is what every sender gets, built by the scheduler from a feed
// entry. An empty Link or Image means the entry had none.
type Article struct {
	Title     string
	Link      string
	Summary   string
	Published float64 // Unix seconds, 0 when undated
	Image     string
	FeedName  string
	UID       string // stable per destination and article, for idempotent services
}

// DigestItem is one headline waiting in a digest.
type DigestItem struct {
	ArticleID string
	Title     string
	Link      string
	Published float64
}

// Digest is one part of a digest, ready for a sender.
type Digest struct {
	Header   string
	Lines    []string
	Items    []DigestItem
	FeedName string
	Part     int
	Parts    int
	UID      string
}
