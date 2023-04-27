package access_control

type AccessType int32

const (
	NONE       AccessType = 0
	GET_ACCESS AccessType = 1 << (iota - 1)
	POST_ACCESS
	PUT_ACCESS
	DELETE_ACCESS
)

func (a AccessType) ToInt32() int32 {
	return int32(a)
}

func (a AccessType) Exist(b int32) bool {
	return (a.ToInt32() & b) > 0
}

func (a AccessType) Add(b int32) int32 {
	return a.ToInt32() | b
}
func (a AccessType) ExistBatch(args ...int32) bool {
	for _, e := range args {
		if (a.ToInt32() & e) <= 0 {
			return false
		}
	}
	return true
}
