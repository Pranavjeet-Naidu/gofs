Conceptual implementation of UnionFS in Golang.
Implemented using [go-fuse](https://github.com/hanwen/go-fuse)
Considering majority of the development is on MacOS, which uses macFUSE, this conflicts with go-fuse. So better to just run it inside a container. 

- building the container locally: docker build -t gofs .
- running the container: docker run --privileged -v $(pwd):/app -it gofs /bin/bash
- to run the code inside the container: 
    cd ..
    cd src
    make build
- on standard linux env: docker build -t gofs .