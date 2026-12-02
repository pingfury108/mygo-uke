#import <AVFoundation/AVFoundation.h>
#import <AudioToolbox/AudioToolbox.h>
#import <CoreMedia/CoreMedia.h>
#import <CoreVideo/CoreVideo.h>
#import <Foundation/Foundation.h>
#import <dispatch/dispatch.h>

#include <math.h>
#include <stdio.h>
#include <stdlib.h>
#include <string.h>
#include <unistd.h>

#include "avf.h"

static void avf_error(char **err, NSString *message) {
    if (err == NULL) {
        return;
    }
    const char *text = message.UTF8String;
    *err = strdup(text != NULL ? text : "AVFoundation error");
}

static NSString *avf_path(const char *path) {
    return [NSString stringWithUTF8String:path];
}

double avf_duration(const char *path, char **err) {
    @autoreleasepool {
        AVURLAsset *asset = [AVURLAsset URLAssetWithURL:
            [NSURL fileURLWithPath:avf_path(path)] options:nil];
        CMTime duration = asset.duration;
        double seconds = CMTimeGetSeconds(duration);
        if (CMTIME_IS_INVALID(duration) || seconds <= 0) {
            avf_error(err, @"无法读取视频时长");
            return 0;
        }
        return seconds;
    }
}

int avf_extract_pcm(const char *src, const char *dst, char **err) {
    @autoreleasepool {
        AVURLAsset *asset = [AVURLAsset URLAssetWithURL:
            [NSURL fileURLWithPath:avf_path(src)] options:nil];
        AVAssetTrack *track = [asset tracksWithMediaType:AVMediaTypeAudio].firstObject;
        if (track == nil) {
            avf_error(err, @"视频没有音轨");
            return 1;
        }
        NSError *error = nil;
        AVAssetReader *reader = [AVAssetReader assetReaderWithAsset:asset error:&error];
        if (reader == nil) {
            avf_error(err, error.localizedDescription);
            return 1;
        }
        NSDictionary *settings = @{
            AVFormatIDKey: @(kAudioFormatLinearPCM),
            AVLinearPCMBitDepthKey: @16,
            AVLinearPCMIsFloatKey: @NO,
            AVLinearPCMIsBigEndianKey: @NO,
            AVLinearPCMIsNonInterleaved: @NO,
            AVSampleRateKey: @16000,
            AVNumberOfChannelsKey: @1,
        };
        AVAssetReaderTrackOutput *output = [[AVAssetReaderTrackOutput alloc]
            initWithTrack:track outputSettings:settings];
        output.alwaysCopiesSampleData = NO;
        if (![reader canAddOutput:output]) {
            avf_error(err, @"无法读取音轨");
            return 1;
        }
        [reader addOutput:output];
        if (![reader startReading]) {
            avf_error(err, reader.error.localizedDescription);
            return 1;
        }
        FILE *file = fopen(dst, "wb");
        if (file == NULL) {
            avf_error(err, @"无法写入 PCM 文件");
            [reader cancelReading];
            return 1;
        }
        CMSampleBufferRef sample = NULL;
        while ((sample = [output copyNextSampleBuffer]) != NULL) {
            CMBlockBufferRef block = CMSampleBufferGetDataBuffer(sample);
            size_t length = block != NULL ? CMBlockBufferGetDataLength(block) : 0;
            if (length > 0) {
                char *bytes = malloc(length);
                if (bytes == NULL) {
                    CFRelease(sample);
                    fclose(file);
                    avf_error(err, @"PCM 缓冲区不足");
                    [reader cancelReading];
                    return 1;
                }
                OSStatus status = CMBlockBufferCopyDataBytes(block, 0, length, bytes);
                if (status != kCMBlockBufferNoErr ||
                    fwrite(bytes, 1, length, file) != length) {
                    free(bytes);
                    CFRelease(sample);
                    fclose(file);
                    avf_error(err, @"PCM 写入失败");
                    [reader cancelReading];
                    return 1;
                }
                free(bytes);
            }
            CFRelease(sample);
        }
        fclose(file);
        if (reader.status == AVAssetReaderStatusFailed ||
            reader.status == AVAssetReaderStatusCancelled) {
            avf_error(err, reader.error.localizedDescription);
            return 1;
        }
        return 0;
    }
}

@interface AVFReaderBox : NSObject
@property(nonatomic, strong) AVAssetReader *reader;
@property(nonatomic, strong) AVAssetReaderVideoCompositionOutput *output;
@property(nonatomic, assign) int width;
@property(nonatomic, assign) int height;
@end

@implementation AVFReaderBox
@end

static CGAffineTransform avf_fill_transform(AVAssetTrack *track, CGSize target) {
    CGSize natural = track.naturalSize;
    CGRect rect = CGRectMake(0, 0, natural.width, natural.height);
    CGAffineTransform preferred = track.preferredTransform;
    CGRect oriented = CGRectApplyAffineTransform(rect, preferred);
    CGFloat sourceWidth = fabs(oriented.size.width);
    CGFloat sourceHeight = fabs(oriented.size.height);
    if (sourceWidth <= 0 || sourceHeight <= 0) {
        return CGAffineTransformIdentity;
    }
    CGFloat scale = MAX(target.width / sourceWidth, target.height / sourceHeight);
    CGAffineTransform transform = CGAffineTransformConcat(
        preferred, CGAffineTransformMakeScale(scale, scale));
    CGRect scaled = CGRectApplyAffineTransform(rect, transform);
    CGFloat dx = (target.width - scaled.size.width) / 2 - scaled.origin.x;
    CGFloat dy = (target.height - scaled.size.height) / 2 - scaled.origin.y;
    return CGAffineTransformConcat(
        transform, CGAffineTransformMakeTranslation(dx, dy));
}

AVFReaderRef *avf_reader_open(
    const char *path, int width, int height, int fps, char **err) {
    @autoreleasepool {
        AVURLAsset *asset = [AVURLAsset URLAssetWithURL:
            [NSURL fileURLWithPath:avf_path(path)] options:nil];
        AVAssetTrack *track = [asset tracksWithMediaType:AVMediaTypeVideo].firstObject;
        if (track == nil) {
            avf_error(err, @"视频没有画面轨道");
            return NULL;
        }
        NSError *error = nil;
        AVAssetReader *reader = [AVAssetReader assetReaderWithAsset:asset error:&error];
        if (reader == nil) {
            avf_error(err, error.localizedDescription);
            return NULL;
        }
        AVMutableVideoComposition *composition = [AVMutableVideoComposition videoComposition];
        composition.renderSize = CGSizeMake(width, height);
        composition.frameDuration = CMTimeMake(1, fps);
        AVMutableVideoCompositionInstruction *instruction =
            [AVMutableVideoCompositionInstruction videoCompositionInstruction];
        instruction.timeRange = CMTimeRangeMake(kCMTimeZero, asset.duration);
        AVMutableVideoCompositionLayerInstruction *layer =
            [AVMutableVideoCompositionLayerInstruction
                videoCompositionLayerInstructionWithAssetTrack:track];
        [layer setTransform:avf_fill_transform(track, CGSizeMake(width, height))
                    atTime:kCMTimeZero];
        instruction.layerInstructions = @[layer];
        composition.instructions = @[instruction];

        AVAssetReaderVideoCompositionOutput *output =
            [[AVAssetReaderVideoCompositionOutput alloc]
                initWithVideoTracks:@[track]
                     videoSettings:@{
                         (id)kCVPixelBufferPixelFormatTypeKey:
                             @(kCVPixelFormatType_32BGRA),
                     }];
        output.videoComposition = composition;
        output.alwaysCopiesSampleData = NO;
        if (![reader canAddOutput:output]) {
            avf_error(err, @"无法读取视频画面");
            return NULL;
        }
        [reader addOutput:output];
        if (![reader startReading]) {
            avf_error(err, reader.error.localizedDescription);
            return NULL;
        }
        AVFReaderBox *box = [[AVFReaderBox alloc] init];
        box.reader = reader;
        box.output = output;
        box.width = width;
        box.height = height;
        return (AVFReaderRef *)(__bridge_retained void *)box;
    }
}

static void avf_copy_bgra_to_rgba(
    const uint8_t *src, size_t srcStride, uint8_t *dst, size_t dstStride,
    int width, int height) {
    for (int y = 0; y < height; y++) {
        const uint8_t *s = src + y * srcStride;
        uint8_t *d = dst + y * dstStride;
        for (int x = 0; x < width; x++) {
            d[0] = s[2];
            d[1] = s[1];
            d[2] = s[0];
            d[3] = s[3];
            s += 4;
            d += 4;
        }
    }
}

int avf_reader_next(
    AVFReaderRef *ref, void *dst, int dst_len, double *pts, char **err) {
    @autoreleasepool {
        if (ref == NULL) {
            avf_error(err, @"视频读取器已关闭");
            return -1;
        }
        AVFReaderBox *box = (__bridge AVFReaderBox *)ref;
        int need = box.width * box.height * 4;
        if (dst == NULL || dst_len < need) {
            avf_error(err, @"视频帧缓冲区太小");
            return -1;
        }
        CMSampleBufferRef sample = [box.output copyNextSampleBuffer];
        if (sample == NULL) {
            if (box.reader.status == AVAssetReaderStatusFailed) {
                avf_error(err, box.reader.error.localizedDescription);
                return -1;
            }
            return 0;
        }
        CVPixelBufferRef pixels = CMSampleBufferGetImageBuffer(sample);
        if (pixels == NULL) {
            CFRelease(sample);
            avf_error(err, @"视频帧没有像素数据");
            return -1;
        }
        CVPixelBufferLockBaseAddress(pixels, kCVPixelBufferLock_ReadOnly);
        const uint8_t *base = CVPixelBufferGetBaseAddress(pixels);
        size_t stride = CVPixelBufferGetBytesPerRow(pixels);
        avf_copy_bgra_to_rgba(base, stride, dst, box.width * 4, box.width, box.height);
        CVPixelBufferUnlockBaseAddress(pixels, kCVPixelBufferLock_ReadOnly);
        if (pts != NULL) {
            *pts = CMTimeGetSeconds(CMSampleBufferGetPresentationTimeStamp(sample));
        }
        CFRelease(sample);
        return 1;
    }
}

void avf_reader_close(AVFReaderRef *ref) {
    if (ref == NULL) {
        return;
    }
    AVFReaderBox *box = (__bridge_transfer AVFReaderBox *)ref;
    [box.reader cancelReading];
    box = nil;
}

@interface AVFWriterBox : NSObject
@property(nonatomic, strong) AVAssetWriter *writer;
@property(nonatomic, strong) AVAssetWriterInput *input;
@property(nonatomic, strong) AVAssetWriterInputPixelBufferAdaptor *adaptor;
@property(nonatomic, assign) int width;
@property(nonatomic, assign) int height;
@property(nonatomic, assign) int fps;
@end

@implementation AVFWriterBox
@end

AVFWriterRef *avf_writer_open(
    const char *path, int width, int height, int fps, int bitrate, char **err) {
    @autoreleasepool {
        NSString *target = avf_path(path);
        [[NSFileManager defaultManager] removeItemAtPath:target error:nil];
        NSError *error = nil;
        AVAssetWriter *writer = [AVAssetWriter
            assetWriterWithURL:[NSURL fileURLWithPath:target]
                      fileType:AVFileTypeMPEG4
                         error:&error];
        if (writer == nil) {
            avf_error(err, error.localizedDescription);
            return NULL;
        }
        NSDictionary *settings = @{
            AVVideoCodecKey: AVVideoCodecTypeH264,
            AVVideoWidthKey: @(width),
            AVVideoHeightKey: @(height),
            AVVideoCompressionPropertiesKey: @{
                AVVideoAverageBitRateKey: @(bitrate),
                AVVideoProfileLevelKey: AVVideoProfileLevelH264HighAutoLevel,
                AVVideoExpectedSourceFrameRateKey: @(fps),
                AVVideoMaxKeyFrameIntervalKey: @(fps * 2),
            },
        };
        AVAssetWriterInput *input = [AVAssetWriterInput
            assetWriterInputWithMediaType:AVMediaTypeVideo
                           outputSettings:settings];
        input.expectsMediaDataInRealTime = NO;
        AVAssetWriterInputPixelBufferAdaptor *adaptor =
            [AVAssetWriterInputPixelBufferAdaptor
                assetWriterInputPixelBufferAdaptorWithAssetWriterInput:input
                                           sourcePixelBufferAttributes:@{
                                               (id)kCVPixelBufferPixelFormatTypeKey:
                                                   @(kCVPixelFormatType_32BGRA),
                                               (id)kCVPixelBufferWidthKey: @(width),
                                               (id)kCVPixelBufferHeightKey: @(height),
                                           }];
        if (![writer canAddInput:input]) {
            avf_error(err, @"无法创建视频编码器");
            return NULL;
        }
        [writer addInput:input];
        if (![writer startWriting]) {
            avf_error(err, writer.error.localizedDescription);
            return NULL;
        }
        [writer startSessionAtSourceTime:kCMTimeZero];
        AVFWriterBox *box = [[AVFWriterBox alloc] init];
        box.writer = writer;
        box.input = input;
        box.adaptor = adaptor;
        box.width = width;
        box.height = height;
        box.fps = fps;
        return (AVFWriterRef *)(__bridge_retained void *)box;
    }
}

static int avf_wait_ready(AVAssetWriterInput *input, int timeoutMS) {
    int waited = 0;
    while (!input.readyForMoreMediaData && waited < timeoutMS) {
        usleep(2000);
        waited += 2;
    }
    return input.readyForMoreMediaData ? 1 : 0;
}

int avf_writer_append(
    AVFWriterRef *ref, const void *rgba, int stride, int index, char **err) {
    @autoreleasepool {
        if (ref == NULL) {
            avf_error(err, @"视频编码器已关闭");
            return 1;
        }
        AVFWriterBox *box = (__bridge AVFWriterBox *)ref;
        if (!avf_wait_ready(box.input, 30000)) {
            avf_error(err, @"视频编码器等待超时");
            return 1;
        }
        CVPixelBufferRef pixels = NULL;
        if (box.adaptor.pixelBufferPool != NULL) {
            CVPixelBufferPoolCreatePixelBuffer(
                NULL, box.adaptor.pixelBufferPool, &pixels);
        }
        if (pixels == NULL) {
            NSDictionary *attributes = @{
                (id)kCVPixelBufferPixelFormatTypeKey:
                    @(kCVPixelFormatType_32BGRA),
                (id)kCVPixelBufferWidthKey: @(box.width),
                (id)kCVPixelBufferHeightKey: @(box.height),
                (id)kCVPixelBufferIOSurfacePropertiesKey: @{},
            };
            CVPixelBufferCreate(
                NULL, box.width, box.height,
                kCVPixelFormatType_32BGRA,
                (__bridge CFDictionaryRef)attributes, &pixels);
        }
        if (pixels == NULL) {
            avf_error(err, @"无法创建视频帧");
            return 1;
        }
        CVPixelBufferLockBaseAddress(pixels, 0);
        uint8_t *base = CVPixelBufferGetBaseAddress(pixels);
        size_t dstStride = CVPixelBufferGetBytesPerRow(pixels);
        const uint8_t *src = rgba;
        for (int y = 0; y < box.height; y++) {
            const uint8_t *s = src + y * stride;
            uint8_t *d = base + y * dstStride;
            for (int x = 0; x < box.width; x++) {
                d[0] = s[2];
                d[1] = s[1];
                d[2] = s[0];
                d[3] = s[3];
                s += 4;
                d += 4;
            }
        }
        CVPixelBufferUnlockBaseAddress(pixels, 0);
        BOOL appended = [box.adaptor appendPixelBuffer:pixels
                                   withPresentationTime:CMTimeMake(index, box.fps)];
        CVPixelBufferRelease(pixels);
        if (!appended) {
            avf_error(err, box.writer.error.localizedDescription);
            return 1;
        }
        return 0;
    }
}

int avf_writer_close(AVFWriterRef *ref, char **err) {
    @autoreleasepool {
        if (ref == NULL) {
            return 0;
        }
        AVFWriterBox *box = (__bridge_transfer AVFWriterBox *)ref;
        [box.input markAsFinished];
        dispatch_semaphore_t done = dispatch_semaphore_create(0);
        [box.writer finishWritingWithCompletionHandler:^{
            dispatch_semaphore_signal(done);
        }];
        if (dispatch_semaphore_wait(
                done, dispatch_time(DISPATCH_TIME_NOW, 60 * NSEC_PER_SEC)) != 0) {
            avf_error(err, @"视频编码收尾超时");
            [box.writer cancelWriting];
            return 1;
        }
        if (box.writer.status != AVAssetWriterStatusCompleted) {
            avf_error(err, box.writer.error.localizedDescription);
            return 1;
        }
        return 0;
    }
}

void avf_writer_abort(AVFWriterRef *ref) {
    if (ref == NULL) {
        return;
    }
    AVFWriterBox *box = (__bridge_transfer AVFWriterBox *)ref;
    [box.writer cancelWriting];
    box = nil;
}

static FourCharCode avf_audio_codec(AVAssetTrack *track) {
    if (track == nil || track.formatDescriptions.count == 0) {
        return 0;
    }
    CMAudioFormatDescriptionRef description =
        (__bridge CMAudioFormatDescriptionRef)track.formatDescriptions.firstObject;
    const AudioStreamBasicDescription *stream =
        CMAudioFormatDescriptionGetStreamBasicDescription(description);
    return stream != NULL ? stream->mFormatID : 0;
}

int avf_mux(
    const char *video, const char *source, const char *output,
    int audio_bitrate, char **err) {
    (void)audio_bitrate;
    @autoreleasepool {
        NSString *target = avf_path(output);
        [[NSFileManager defaultManager] removeItemAtPath:target error:nil];
        AVURLAsset *videoAsset = [AVURLAsset URLAssetWithURL:
            [NSURL fileURLWithPath:avf_path(video)] options:nil];
        AVURLAsset *sourceAsset = [AVURLAsset URLAssetWithURL:
            [NSURL fileURLWithPath:avf_path(source)] options:nil];
        AVAssetTrack *videoTrack =
            [videoAsset tracksWithMediaType:AVMediaTypeVideo].firstObject;
        if (videoTrack == nil) {
            avf_error(err, @"渲染结果没有视频轨");
            return 1;
        }
        AVAssetTrack *audioTrack =
            [sourceAsset tracksWithMediaType:AVMediaTypeAudio].firstObject;
        AVMutableComposition *composition = [AVMutableComposition composition];
        NSError *error = nil;
        AVMutableCompositionTrack *videoCompositionTrack =
            [composition addMutableTrackWithMediaType:AVMediaTypeVideo
                                      preferredTrackID:kCMPersistentTrackID_Invalid];
        if (![videoCompositionTrack insertTimeRange:
                CMTimeRangeMake(kCMTimeZero, videoAsset.duration)
                                          ofTrack:videoTrack
                                           atTime:kCMTimeZero
                                            error:&error]) {
            avf_error(err, error.localizedDescription);
            return 1;
        }
        if (audioTrack != nil) {
            CMTime range = CMTimeMinimum(videoAsset.duration, sourceAsset.duration);
            AVMutableCompositionTrack *audioCompositionTrack =
                [composition addMutableTrackWithMediaType:AVMediaTypeAudio
                                          preferredTrackID:kCMPersistentTrackID_Invalid];
            if (![audioCompositionTrack insertTimeRange:
                    CMTimeRangeMake(kCMTimeZero, range)
                                              ofTrack:audioTrack
                                               atTime:kCMTimeZero
                                                error:&error]) {
                avf_error(err, error.localizedDescription);
                return 1;
            }
        }
        FourCharCode codec = avf_audio_codec(audioTrack);
        BOOL passthrough = (audioTrack == nil || codec == kAudioFormatMPEG4AAC);
        NSString *preset = passthrough
            ? AVAssetExportPresetPassthrough
            : AVAssetExportPresetHighestQuality;
        AVAssetExportSession *session =
            [AVAssetExportSession exportSessionWithAsset:composition presetName:preset];
        if (session == nil) {
            avf_error(err, @"无法创建视频合成任务");
            return 1;
        }
        session.outputURL = [NSURL fileURLWithPath:target];
        session.outputFileType = AVFileTypeMPEG4;
        session.shouldOptimizeForNetworkUse = YES;
        dispatch_semaphore_t done = dispatch_semaphore_create(0);
        [session exportAsynchronouslyWithCompletionHandler:^{
            dispatch_semaphore_signal(done);
        }];
        if (dispatch_semaphore_wait(
                done, dispatch_time(DISPATCH_TIME_NOW, 300 * NSEC_PER_SEC)) != 0) {
            [session cancelExport];
            avf_error(err, @"视频合成超时");
            return 1;
        }
        if (session.status != AVAssetExportSessionStatusCompleted) {
            avf_error(err, session.error.localizedDescription);
            return 1;
        }
        return 0;
    }
}
