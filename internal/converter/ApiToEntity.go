
																																																			func UserAPIToUserEntity(request *coreAPIModel.User) entity.User {
																																																				e := entity.User{

																																																					UUID:              request.UUID,
																																																					Email:             request.Email,
																																																					Password:          request.Password,
																																																					IsPasswordSet:     request.IsPasswordSet,
																																																					FirstName:         request.FirstName,
																																																					LastName:          request.LastName,
																																																					Status:            request.Status,
																																																					LastLoginAt:       request.LastLoginAt,
																																																					SessionToken:      request.SessionToken,
																																																					RegisteredFromUrl: request.RegisteredFromUrl,
																																																				}

																																																				return e
																																																			}
																																																			func UpdateUserAPIRequestToUserEntity(request *coreAPIModel.UpdateUserRequest) entity.User {
																																																				e := entity.User{

																																																					UUID:              request.UUID,
																																																					Email:             request.Email,
																																																					Password:          request.Password,
																																																					IsPasswordSet:     request.IsPasswordSet,
																																																					FirstName:         request.FirstName,
																																																					LastName:          request.LastName,
																																																					Status:            request.Status,
																																																					LastLoginAt:       request.LastLoginAt,
																																																					SessionToken:      request.SessionToken,
																																																					RegisteredFromUrl: request.RegisteredFromUrl,
																																																				}

																																																				return e
																																																			}
		


