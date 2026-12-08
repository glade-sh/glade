Compression.ZipWriter w = new Compression.ZipWriter();
w.setMethod(Compression.Method.DEFLATED);
w.addEntry('a.txt', Blob.valueOf('alpha'));
Compression.ZipReader z = new Compression.ZipReader(w.getArchive());
observed = 'ZIP_OK ' + EncodingUtil.convertToHex(z.extract('a.txt'));
