
package service

import (
	"context"

	"github.com/kiro_testing/go.mod/entity"
	"github.com/kiro_testing/go.mod/entity/filters"
	"github.com/kiro_testing/go.mod/pkg/errors"
)
//-----==-----==DO NOT ADD CODE BELOW THIS LINE------
type UserService interface {
	
		CreateUser(ctx context.Context, user entity.User) (int, errors.Response)
	
	
		PartialUpdateUser(ctx context.Context, user entity.User) errors.Response
	
	
	
	
		GetUserbyID(ctx context.Context, userID int) (entity.User, errors.Response)
	
	
		ListUser(ctx context.Context,  filter *filters.ListFilter) (int, []entity.User, errors.Response)
	
}
