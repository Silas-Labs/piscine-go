#ls -1 -A -R -a | sed "s/\.sh//" | sort -r

find . -type f -name "*.sh" | sed 's|^./||' |sed 's/\.sh$//' | awk -F/ '{print $NF}'|sort -r