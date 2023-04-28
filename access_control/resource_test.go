package access_control

import (
	"fmt"
	"testing"
)

func TestResource_IsSubResource(t *testing.T) {
	fmt.Println(DataConnection.IsSubResource())
	fmt.Println(BusinessDomain.IsSubResource())
	fmt.Println(UnpublishedBusinessModel.IsSubResource())
}
