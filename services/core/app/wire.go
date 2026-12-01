
//-----==-----==DO NOT ADD CODE BELOW THIS LINE------

 repo.NewUserRepoImpl,
 wire.Bind(new(service.UserRepo), new(*repo.UserRepoImpl)),

 service.NewUserServiceImpl,
 wire.Bind(new(service.UserService), new(*service.UserServiceImpl)),

