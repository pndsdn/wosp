installation_path := "/usr/local/bin"
install ip=installation_path: build
    sudo cp wosp {{ip}}/wosp
    rm wosp

build:
    go build

clean:
    rm wosp