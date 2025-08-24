# simple face detection utility in golang
This is a simple face detection utility software written in golang using [go-face](https://github.com/Kagami/go-face) library. This is just a small example for the library usage.

## get started
Read the [official documentation](https://pkg.go.dev/github.com/Kagami/go-face#section-readme) for configuring your machine.

## proceed to this repo

```
# clone the repo
git clone https://github.com/mhs003/tiny-facematch
cd tiny-facematch/

# verify dependencies
go mod tidy

# download models
make dl-models

# build
make build

# test
make test

# or
./tiny-facematch ./images/face02.jpg ./images/face03.jpg

# specify distance boundary (distance = match distance between two faces | less distance means more accurate match)
./tiny-facematch ./images/face02.jpg ./images/face03.jpg 70
```