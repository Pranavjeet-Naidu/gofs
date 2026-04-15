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
docker run --privileged --rm -it gofs /bin/bash
```
- The `Gofs` binary is now pre-built in the container at `/app/Gofs`.

Basic testing for Layer stacking + Visibility:
- Inside the container, create the test directories:
```bash 
mkdir -p /tmp/upper /tmp/lower /tmp/mnt
```
- create a file in lower: 
```bash
echo "This is a file in the lower layer" > /tmp/lower/base.txt
```
- run:
```bash
/app/Gofs -upper /tmp/upper -lower /tmp/lower -mnt /tmp/mnt &
```
- this should create a union of both these directories and then mount it to /tmp/mnt
- verify this mount: 
  ```bash
  ls /tmp/mnt
  ```
- unmounting the fs: 
  ```bash
  fusermount -u /tmp/mnt
  ```
to test if read works: 

- mount again: 
  ```bash
  /app/Gofs -upper /tmp/upper -lower /tmp/lower -mnt /tmp/mnt &
  ```

- try to read: 
  ```bash
  cat /tmp/mnt/base.txt
  ```

to test if copy-on-write works:

- Unmount and Re-mount:
  ```bash
  fusermount -u /tmp/mnt
  /app/Gofs -upper /tmp/upper -lower /tmp/lower -mnt /tmp/mnt &
  ```

- Try to modify a lower file:
  ```bash
  echo "new content" >> /tmp/mnt/base.txt
  ```

- Verify the results:
  - `cat /tmp/mnt/base.txt` should show the new content.
  - `cat /tmp/upper/base.txt` should now exist and show the new content.
  - `cat /tmp/lower/base.txt` should still be the original, untouched.

to test file deletion (whiteout):

- First, create a file to be deleted in the lower directory:
  ```bash
  echo "This file will be deleted" > /tmp/lower/delete_me.txt
  ```

- Mount the filesystem:
  ```bash
  /app/Gofs -upper /tmp/upper -lower /tmp/lower -mnt /tmp/mnt &
  ```

- Delete the file from the mount point:
  ```bash
  rm /tmp/mnt/delete_me.txt
  ```

- Verify the results:
  - `ls /tmp/mnt/delete_me.txt` should report "No such file or directory".
  - `ls /tmp/lower/delete_me.txt` should show the file still exists in the lower directory.
  - `ls /tmp/upper/.wh.delete_me.txt` should show that a whiteout file has been created in the upper directory.
  ```

## Running the Test Suite

To run the automated test suite, you can use the `Makefile`. This will build the `Gofs` binary and then run the test script.

```bash
make test
```

This will execute the `tests/test_script.sh` script, which performs a series of tests for layer visibility, copy-on-write, and the whiteout mechanism.

### Running Tests in Docker

To ensure a consistent test environment, you can run the tests inside a Docker container. This is the recommended way to run the tests.

```bash
make test-docker
```

This command will build the Docker image and then execute the test suite within the container.

