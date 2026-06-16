package imap

// ThreadAlgorithm 表示 THREAD 命令使用的线索化算法（RFC 5256）。
type ThreadAlgorithm string

const (
	ThreadOrderedSubject ThreadAlgorithm = "ORDEREDSUBJECT" // 有序主题算法
	ThreadReferences     ThreadAlgorithm = "REFERENCES"     // 引用算法
)
