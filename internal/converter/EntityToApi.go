
														

																																				func UserEntityToUserAPIModelResponse(e entity.User) coreAPIModel.UserResponse {
																																					list := coreAPIModel.UserResponse{

																																						ID:                e.ID,
																																						UUID:              e.UUID,
																																						Email:             e.Email,
																																						Password:          e.Password,
																																						IsPasswordSet:     e.IsPasswordSet,
																																						FirstName:         e.FirstName,
																																						LastName:          e.LastName,
																																						Status:            e.Status,
																																						LastLoginAt:       e.LastLoginAt,
																																						SessionToken:      e.SessionToken,
																																						RegisteredFromUrl: e.RegisteredFromUrl,
																																					}
																																					return list
																																				}
