#!/usr/bin/env bash
# Validate sibling checkouts without modifying their assets.
set -euo pipefail
cd "$(dirname "$0")/.."
root=$PWD
web=$root/../jadwal-sholat-web
android=$root/../jadwal-sholat-kotlin
garmin=$root/../jadwal-sholat-garmin
tmp=$(mktemp -d)
trap 'rm -rf -- "$tmp"' EXIT
ln -s "$root" "$tmp/jadwal-sholat-api"
mkdir -p "$tmp"/{web,kotlin,garmin}/tools "$tmp"/web/data "$tmp"/kotlin/app/src/main/assets \
  "$tmp"/garmin/JadwalSholatGarmin/{resources/strings,source}
cp "$web"/tools/sync.py "$tmp"/web/tools/
cp "$web"/sw.js "$tmp"/web/
cp "$android"/tools/sync.py "$tmp"/kotlin/tools/
cp "$garmin"/tools/cities.py "$tmp"/garmin/tools/
for generator in "$tmp"/{web,kotlin,garmin}/tools/*.py; do python3 "$generator"; done
for file in web/sw.js web/data/{archive,cities}.js kotlin/app/src/main/assets/{cities.tsv,sihat.bin} \
    garmin/JadwalSholatGarmin/{resources/strings/cities.xml,source/Provinces.mc}; do
    cmp "$tmp/$file" "$root/../jadwal-sholat-$file"
done
go run ./tools/parity > "$tmp/samples.csv"
test "$(wc -l < "$tmp/samples.csv")" -eq 3655
(cd "$web"; node compare.js "$tmp/samples.csv")
(cd "$garmin"; node tools/check.cjs "$tmp/samples.csv")
cd "$android"
src=app/src/main/java/id/my/ionlinestudio/jadwalsholatindonesia/data
sources=("$src/Tiered.kt" "$src/Schedules.kt" tools/Compare.kt)
if [[ -n ${KOTLIN_LIB:-} ]]; then
    java -cp "$KOTLIN_LIB/*" org.jetbrains.kotlin.cli.jvm.K2JVMCompiler -no-reflect -no-stdlib \
        -cp "$KOTLIN_LIB/kotlin-stdlib.jar" -d "$tmp/classes" "${sources[@]}"
    java -cp "$KOTLIN_LIB/*:$tmp/classes" CompareKt "$tmp/samples.csv"
else
    kotlinc "${sources[@]}" -include-runtime -d "$tmp/check.jar"
    java -jar "$tmp/check.jar" "$tmp/samples.csv"
fi
