- Conceptual implementation of UnionFS in Golang.
- Implemented using [go-fuse](https://github.com/hanwen/go-fuse)
- Considering majority of the development is on MacOS, which uses macFUSE, this conflicts with go-fuse. So better to just run it inside a container. 

Steps to run: 
- building the container locally: 
```bash
docker build -t gofs .
`````
- running the container: 
```bash
docker run --privileged \ -v $(pwd):/src \ -it gofs bin/bash
```
- to run the code inside the container: 
```bash
cd ..
cd src
make build
```
- on standard linux env: 
```bash
make build 
```

Basic testing for Layer stacking + Visibility: 
- add some dummy upper, lower, mnt directories in /tmp
- run: 
```bash
make build 
```
- run:
```bash
./Gofs -upper /tmp/upper -lower /tmp/lower -mnt /tmp/mnt 
```
(use & to run in background)

- this should create a union of both these directories and then mount it to /tmp/mnt
- verify this mount: 
  ```bash
  ls mnt
  ```
- unmounting the fs: 
  ```bash
  fusermount -u ../tmp/mnt
  ```
to test if read works: 

- rebuild: 
  ```bash
  make build
  ```

- mount again: 
  ```bash
  ./Gofs ../tmp/lower ../tmp/upper ../tmp/mnt &
  ```

- try to read: 
  ```bash
  cat ../tmp/mnt/base.txt
  ```
