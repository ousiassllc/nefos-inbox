package com.wails.app;

import java.io.File;
import java.io.FileOutputStream;
import java.io.IOException;
import java.io.InputStream;
import java.io.OutputStream;
import java.io.RandomAccessFile;

/**
 * 添付に選んだファイルのコピー先（cache/wails-picker）の扱い。Android に依存せず JVM でテストできる（#511）。
 *
 * <p>上限を超えるファイルは全体をコピーしない。代わりに上限+1 バイトの「穴だけのファイル」（sparse。実際のディスク使用量は
 * ほぼ 0）を置いてパスを返し、Go の既存の経路（AddAttachments が stat して ATTACHMENT_TOO_LARGE）で却下させる。
 * パスを返さないと Go は「何も選ばれなかった」と同じ扱いになり、利用者に理由が伝わらない。
 */
final class PickerCache {
    /** 添付の上限。Go 側の composecore.attachmentLimitBytes（25MB）と同じ値にすること。 */
    static final long LIMIT_BYTES = 25L * 1024 * 1024;

    private PickerCache() {}

    /**
     * in を out へコピーする。declaredSize（OpenableColumns.SIZE。不明なら -1）が limit を超える、またはコピー中に
     * limit を超えたときは、書きかけの out を消して、limit+1 バイトの穴だけのファイルを out に置く。
     * 戻り値は limit を超えたか。
     */
    static boolean copyLimited(InputStream in, long declaredSize, File out, long limit) throws IOException {
        if (declaredSize > limit) {
            placeholder(out, limit);
            return true;
        }
        long copied = 0;
        boolean over = false;
        try (OutputStream os = new FileOutputStream(out)) {
            byte[] buf = new byte[64 * 1024];
            int n;
            while ((n = in.read(buf)) > 0) {
                copied += n;
                if (copied > limit) {
                    over = true;
                    break;
                }
                os.write(buf, 0, n);
            }
        } catch (IOException | RuntimeException e) {
            out.delete();
            throw e;
        }
        if (over) {
            placeholder(out, limit);
        }
        return over;
    }

    private static void placeholder(File out, long limit) throws IOException {
        out.delete();
        try (RandomAccessFile f = new RandomAccessFile(out, "rw")) {
            f.setLength(limit + 1);
        }
    }

    /** dir の中身を消す（dir 自身は残す）。無ければ何もしない。起動時に cache/wails-picker を空にする。 */
    static void clear(File dir) {
        File[] children = dir.listFiles();
        if (children == null) return;
        for (File c : children) {
            deleteRecursively(c);
        }
    }

    private static void deleteRecursively(File f) {
        if (f.isDirectory() && !java.nio.file.Files.isSymbolicLink(f.toPath())) {
            File[] children = f.listFiles();
            if (children != null) {
                for (File c : children) deleteRecursively(c);
            }
        }
        f.delete();
    }
}
