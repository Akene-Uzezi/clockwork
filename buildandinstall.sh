set -e

go build -o clockwork .

sudo mv timer /usr/bin/clockwork
