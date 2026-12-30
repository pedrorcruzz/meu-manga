# Shuho Sato (official site)

- Page: <https://densho810.com/free/> — English edition, 13 volumes.
- Files: `free/dl/enbjNNN.zip` (360–480 MB each); covers: `free/img/img-free-N.png`,
  where `0` is volume 1.
- Terms (2012, revised 2017): copying, redistribution and adaptation allowed,
  commercial or not. Conditions: keep the title **Give My Regards to Black Jack** and
  the author **SHUHO SATO** unaltered; no Kindle Store distribution. The sequel
  ("New Give My Regards…") is **not** covered.

## Reading while downloading

Each ZIP holds one deflated, **linearized** PDF. Every page declares its image
(`/XObject<</Im0 N 0 R>>`) before the image shows up, and images are plain JPEGs with a
direct `/Length`. `bookfile.ZippedPDF` walks the stream and emits each page as soon as
its image arrives (about 30 MB of RAM, nothing on disk).

An image used by several pages (volume 1 repeats a divider 12 times) is only stored at
the end of the file, so those pages arrive last. The total comes from `/N` in the
linearization dictionary; a mismatch fails the chapter.

The server gives roughly 0.5 MB/s and supports `Range`, which the resume needs.
