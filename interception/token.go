package interception

import "context"

func TokenFromContext(ctx context.Context) (string, error) {
	v := ctx.Value(Token)
	if v == nil {
		return "", ErrNotExist
	}

	t, ok := v.(string)
	if !ok {
		return "", ErrUnexpectedType
	}

	return t, nil
}
