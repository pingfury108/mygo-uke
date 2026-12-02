#ifndef MYGO_UKE_AVF_H
#define MYGO_UKE_AVF_H

#ifdef __cplusplus
extern "C" {
#endif

typedef struct AVFReaderRef AVFReaderRef;
typedef struct AVFWriterRef AVFWriterRef;

double avf_duration(const char *path, char **err);
int avf_extract_pcm(const char *src, const char *dst, char **err);

AVFReaderRef *avf_reader_open(const char *path, int w, int h, int fps, char **err);
int avf_reader_next(AVFReaderRef *reader, void *dst, int dst_len, double *pts, char **err);
void avf_reader_close(AVFReaderRef *reader);

AVFWriterRef *avf_writer_open(
    const char *path, int w, int h, int fps, int bitrate, char **err);
int avf_writer_append(
    AVFWriterRef *writer, const void *rgba, int stride, int index, char **err);
int avf_writer_close(AVFWriterRef *writer, char **err);
void avf_writer_abort(AVFWriterRef *writer);

int avf_mux(
    const char *video, const char *source, const char *output,
    int audio_bitrate, char **err);

#ifdef __cplusplus
}
#endif

#endif
