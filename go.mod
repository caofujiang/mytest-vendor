module mytest

go 1.25.4

require (
	github.com/caofujiang/testvendor v0.0.0-00010101000000-000000000000
	myprivaterepo.com/myorg/mypackage v1.0.0
)

require github.com/google/uuid v1.6.0 // indirect

replace myprivaterepo.com/myorg/mypackage => ./local/myprivaterepo.com/myorg/mypackage

replace github.com/caofujiang/testvendor => /tmp/testvendor
