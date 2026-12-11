# Build the shop
build target="all" +files="main":
    echo build

[doc("Run the checks")]
check *args:
    echo check

[private]
secret:
    echo secret

_helper:
    echo helper

plain:
    echo `touch evil-marker`
