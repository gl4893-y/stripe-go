package stripe_test

import (
	"context"
	"testing"

	assert "github.com/stretchr/testify/require"
	stripe "github.com/stripe/stripe-go/v87"
	. "github.com/stripe/stripe-go/v87/testing"
)

func TestSourceDetach(t *testing.T) {
	sc := stripe.NewClient(TestAPIKey)
	source, err := sc.V1Sources.Detach(context.TODO(), "src_123", &stripe.SourceDetachParams{
		Customer: stripe.String("cus_123"),
	})
	assert.Nil(t, err)
	assert.NotNil(t, source)
}

func TestSourceDetach_NilParams(t *testing.T) {
	sc := stripe.NewClient(TestAPIKey)
	source, err := sc.V1Sources.Detach(context.TODO(), "src_123", nil)
	assert.Nil(t, source)
	assert.EqualError(t, err, "invalid source detach params: Customer needs to be set")
}

func TestSourceDetach_MissingCustomer(t *testing.T) {
	sc := stripe.NewClient(TestAPIKey)
	source, err := sc.V1Sources.Detach(context.TODO(), "src_123", &stripe.SourceDetachParams{})
	assert.Nil(t, source)
	assert.EqualError(t, err, "invalid source detach params: Customer needs to be set")
}
