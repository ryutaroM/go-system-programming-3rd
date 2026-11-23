init directory:
    mkdir "{{ directory }}" && cd "{{ directory }}" && dir="{{ directory }}" && go mod init "${dir##*/}"
