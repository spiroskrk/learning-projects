interview_no=$(head -179 streets/Buckingham_Place | tail -n 1 | cut -d '#' -f 2)
echo $interview_no
interview=$(cat interviews/"interview-$interview_no")

car_color=$($interview | grep -oE "[a-zA-Z]+ Honda" | awk '{print $1}')
car_make=$($interview | grep -ioE "blue [a-zA-Z]+" | awk '{print $2}')
plate_start=$($interview | sed -n 's/.*starts with "\([^"]*\)".*/\1/p')
plate_end=$($interview | sed -n 's/.*ends with "\([^"]*\)".*/\1/p')

MAIN_SUSPECT=$(grep -A 5 "${plate_start}.*${plate_end}$" mystery/vehicles | awk -v RS="--" \
-v h="6" \
-v c="$car_color" \
-v m="$car_make" \
'$0 ~ "Height: (["h"-9]|[1-9][0-9])\047" && $0 ~ "Color: "c && $0 ~ "Make: "m {print "--" $0 "--"}')

echo $MAIN_SUSPECT