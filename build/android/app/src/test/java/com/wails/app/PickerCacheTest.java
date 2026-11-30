package com.wails.app;

import static org.junit.Assert.assertArrayEquals;
import static org.junit.Assert.assertEquals;
import static org.junit.Assert.assertFalse;
import static org.junit.Assert.assertTrue;
import static org.junit.Assert.fail;

import org.junit.Rule;
import org.junit.Test;
import org.junit.rules.TemporaryFolder;

import java.io.ByteArrayInputStream;
import java.io.File;
import java.io.IOException;
import java.io.InputStream;
import java.nio.charset.StandardCharsets;
import java.nio.file.Files;

/** PickerCache のユニットテスト（JVM）。添付のコピーの上限と、起動時の掃除（#511）。 */
public class PickerCacheTest {
    @Rule public TemporaryFolder tmp = new TemporaryFolder();

    /** 読まれたバイト数を数える（宣言サイズが上限超ならコピーを始めないことの確認用）。 */
    private static final class CountingStream extends InputStream {
        private final long total;
        long read;

        CountingStream(long total) { this.total = total; }

        @Override public int read() {
            if (read >= total) return -1;
            read++;
            return 'a';
        }
    }

    @Test public void limitMatchesGo() {
        assertEquals(25L * 1024 * 1024, PickerCache.LIMIT_BYTES);
    }

    @Test public void copyLimited_copiesWithinLimit() throws IOException {
        byte[] data = "hello".getBytes(StandardCharsets.UTF_8);
        File out = new File(tmp.getRoot(), "a.txt");
        assertFalse(PickerCache.copyLimited(new ByteArrayInputStream(data), 5, out, 5));
        assertArrayEquals(data, Files.readAllBytes(out.toPath()));
    }

    @Test public void copyLimited_unknownSizeWithinLimit() throws IOException {
        byte[] data = "hello".getBytes(StandardCharsets.UTF_8);
        File out = new File(tmp.getRoot(), "a.txt");
        assertFalse(PickerCache.copyLimited(new ByteArrayInputStream(data), -1, out, 5));
        assertArrayEquals(data, Files.readAllBytes(out.toPath()));
    }

    @Test public void copyLimited_declaredOverLimit_doesNotCopy() throws IOException {
        CountingStream in = new CountingStream(1000);
        File out = new File(tmp.getRoot(), "big.bin");
        assertTrue(PickerCache.copyLimited(in, 1000, out, 10));
        assertEquals("中身は読まない", 0, in.read);
        assertEquals("Go が上限超過として却下できる大きさ", 11, out.length());
    }

    @Test public void copyLimited_overLimitWhileCopying_abortsAndLeavesNoPartialCopy() throws IOException {
        CountingStream in = new CountingStream(1_000_000);
        File out = new File(tmp.getRoot(), "big.bin");
        assertTrue("サイズ不明（-1）でもコピー中に超えれば打ち切る", PickerCache.copyLimited(in, -1, out, 100_000));
        assertTrue("上限+1 バイトを読んだところで止める", in.read < 200_000);
        assertEquals("書きかけではなく上限超過の印", 100_001, out.length());
    }

    @Test public void copyLimited_readErrorDeletesPartialFile() throws IOException {
        InputStream failing = new InputStream() {
            private int n;
            @Override public int read() throws IOException {
                if (n++ < 3) return 'a';
                throw new IOException("boom");
            }
        };
        File out = new File(tmp.getRoot(), "a.txt");
        try {
            PickerCache.copyLimited(failing, -1, out, 100);
            fail("IOException が出るはず");
        } catch (IOException expected) {
            assertFalse("書きかけのファイルを残さない", out.exists());
        }
    }

    @Test public void clear_emptiesDirectoryButKeepsIt() throws IOException {
        File dir = tmp.newFolder("wails-picker");
        File sub = new File(dir, "123456");
        assertTrue(sub.mkdirs());
        Files.write(new File(sub, "契約書.pdf").toPath(), new byte[] {1, 2, 3});
        Files.write(new File(dir, "stray").toPath(), new byte[] {1});

        PickerCache.clear(dir);

        assertTrue(dir.isDirectory());
        assertEquals(0, dir.list().length);
    }

    @Test public void clear_missingDirectoryIsNoop() {
        PickerCache.clear(new File(tmp.getRoot(), "none"));
    }
}
