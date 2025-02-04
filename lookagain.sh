#ls -1 -A -R -a | sed "s/\.sh//" | sort -r

find . -maxdepth 6 -type f -name "*.sh" | sed 's|^./||' |sed 's/\.sh$//' | sort -r