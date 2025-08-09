package service

import (
	"context"
	"encoding/json"
	"fmt"
	"io/ioutil"
	"log"
	"os"
	"path/filepath"
	"time"

	"github.com/google/uuid"
	"google.golang.org/grpc"
	"google.golang.org/protobuf/types/known/timestamppb"

	mediav1 "github.com/protobuf-multigit-poc/media-service/pkg/gen/media/v1"
	statisticsv1 "github.com/protobuf-multigit-poc/media-service/pkg/gen/statistics/v1"
	timestampv1 "github.com/protobuf-multigit-poc/media-service/pkg/gen/timestamp/v1"
)

type MediaService struct {
	mediav1.UnimplementedMediaStreamingServiceServer
	timestampClient timestampv1.TimestampServiceClient
	dataDir         string
}

type VideoData struct {
	ID               string                 `json:"id"`
	Title            string                 `json:"title"`
	Description      string                 `json:"description"`
	DurationSeconds  int64                  `json:"duration_seconds"`
	AvailableFormats []mediav1.StreamFormat `json:"available_formats"`
	ThumbnailURL     string                 `json:"thumbnail_url"`
	UploadedAt       time.Time              `json:"uploaded_at"`
}

func NewMediaService() *MediaService {
	// Connect to timestamp service
	conn, err := grpc.Dial("localhost:50051", grpc.WithInsecure())
	if err != nil {
		log.Printf("Warning: Could not connect to timestamp service: %v", err)
	}

	var timestampClient timestampv1.TimestampServiceClient
	if conn != nil {
		timestampClient = timestampv1.NewTimestampServiceClient(conn)
	}

	dataDir := "data"
	os.MkdirAll(dataDir, 0755)

	service := &MediaService{
		timestampClient: timestampClient,
		dataDir:         dataDir,
	}

	// Initialize sample videos
	service.initializeSampleVideos()

	return service
}

func (s *MediaService) initializeSampleVideos() {
	sampleVideos := []VideoData{
		{
			ID:              "video1",
			Title:           "Sample Video 1",
			Description:     "A sample video for testing",
			DurationSeconds: 300,
			AvailableFormats: []mediav1.StreamFormat{
				mediav1.StreamFormat_STREAM_FORMAT_HLS,
				mediav1.StreamFormat_STREAM_FORMAT_WEBRTC,
			},
			ThumbnailURL: "https://example.com/thumb1.jpg",
			UploadedAt:   time.Now().AddDate(0, 0, -1),
		},
		{
			ID:              "video2",
			Title:           "Sample Video 2",
			Description:     "Another sample video for testing",
			DurationSeconds: 480,
			AvailableFormats: []mediav1.StreamFormat{
				mediav1.StreamFormat_STREAM_FORMAT_HLS,
				mediav1.StreamFormat_STREAM_FORMAT_DASH,
			},
			ThumbnailURL: "https://example.com/thumb2.jpg",
			UploadedAt:   time.Now().AddDate(0, 0, -2),
		},
	}

	// Save sample videos to file
	videosFile := filepath.Join(s.dataDir, "videos.json")
	if _, err := os.Stat(videosFile); os.IsNotExist(err) {
		data, _ := json.MarshalIndent(sampleVideos, "", "  ")
		ioutil.WriteFile(videosFile, data, 0644)
	}
}

func (s *MediaService) ListVideos(ctx context.Context, req *mediav1.ListVideosRequest) (*mediav1.ListVideosResponse, error) {
	videos, err := s.loadVideos()
	if err != nil {
		return nil, fmt.Errorf("failed to load videos: %v", err)
	}

	// Convert to proto format
	protoVideos := make([]*mediav1.Video, 0, len(videos))
	for _, video := range videos {
		protoVideo := &mediav1.Video{
			Id:               video.ID,
			Title:            video.Title,
			Description:      video.Description,
			DurationSeconds:  video.DurationSeconds,
			AvailableFormats: video.AvailableFormats,
			ThumbnailUrl:     video.ThumbnailURL,
			UploadedAt:       timestamppb.New(video.UploadedAt),
		}
		protoVideos = append(protoVideos, protoVideo)
	}

	// Apply pagination
	offset := int(req.Offset)
	limit := int(req.Limit)
	if limit == 0 {
		limit = 10
	}

	total := len(protoVideos)
	end := offset + limit
	if end > total {
		end = total
	}
	if offset > total {
		offset = total
	}

	result := protoVideos[offset:end]

	return &mediav1.ListVideosResponse{
		Videos:     result,
		TotalCount: int64(total),
		Offset:     int32(offset),
		Limit:      int32(limit),
	}, nil
}

func (s *MediaService) GetVideo(ctx context.Context, req *mediav1.GetVideoRequest) (*mediav1.GetVideoResponse, error) {
	videos, err := s.loadVideos()
	if err != nil {
		return &mediav1.GetVideoResponse{
			Success:      false,
			ErrorMessage: fmt.Sprintf("Failed to load videos: %v", err),
		}, nil
	}

	for _, video := range videos {
		if video.ID == req.VideoId {
			protoVideo := &mediav1.Video{
				Id:               video.ID,
				Title:            video.Title,
				Description:      video.Description,
				DurationSeconds:  video.DurationSeconds,
				AvailableFormats: video.AvailableFormats,
				ThumbnailUrl:     video.ThumbnailURL,
				UploadedAt:       timestamppb.New(video.UploadedAt),
			}

			return &mediav1.GetVideoResponse{
				Video:   protoVideo,
				Success: true,
			}, nil
		}
	}

	return &mediav1.GetVideoResponse{
		Success:      false,
		ErrorMessage: "Video not found",
	}, nil
}

func (s *MediaService) GetStreamUrl(ctx context.Context, req *mediav1.GetStreamUrlRequest) (*mediav1.GetStreamUrlResponse, error) {
	// Generate mock stream URLs
	var baseURL string
	switch req.Format {
	case mediav1.StreamFormat_STREAM_FORMAT_HLS:
		baseURL = fmt.Sprintf("https://stream.example.com/hls/%s/playlist.m3u8", req.VideoId)
	case mediav1.StreamFormat_STREAM_FORMAT_WEBRTC:
		baseURL = fmt.Sprintf("wss://stream.example.com/webrtc/%s", req.VideoId)
	case mediav1.StreamFormat_STREAM_FORMAT_DASH:
		baseURL = fmt.Sprintf("https://stream.example.com/dash/%s/manifest.mpd", req.VideoId)
	default:
		return &mediav1.GetStreamUrlResponse{
			Success:      false,
			ErrorMessage: "Unsupported stream format",
		}, nil
	}

	// URL expires in 1 hour
	expiresAt := timestamppb.New(time.Now().Add(time.Hour))

	return &mediav1.GetStreamUrlResponse{
		StreamUrl: baseURL,
		Format:    req.Format,
		Quality:   req.Quality,
		ExpiresAt: expiresAt,
		Success:   true,
	}, nil
}

func (s *MediaService) RecordLike(ctx context.Context, req *mediav1.RecordLikeRequest) (*mediav1.RecordLikeResponse, error) {
	return s.recordStatistic(ctx, req.VideoId, req.StreamFormat, statisticsv1.StatisticType_STATISTIC_TYPE_LIKE, req.UserId)
}

func (s *MediaService) RecordUnlike(ctx context.Context, req *mediav1.RecordUnlikeRequest) (*mediav1.RecordUnlikeResponse, error) {
	return s.recordStatistic(ctx, req.VideoId, req.StreamFormat, statisticsv1.StatisticType_STATISTIC_TYPE_UNLIKE, req.UserId)
}

func (s *MediaService) recordStatistic(ctx context.Context, videoID string, format mediav1.StreamFormat, statType statisticsv1.StatisticType, userID string) (*mediav1.RecordLikeResponse, error) {
	// Get timestamp from timestamp service
	var timestamp *timestamppb.Timestamp
	if s.timestampClient != nil {
		resp, err := s.timestampClient.GetCurrentTimestamp(ctx, &timestampv1.GetCurrentTimestampRequest{})
		if err != nil {
			log.Printf("Warning: Failed to get timestamp from service: %v", err)
			timestamp = timestamppb.Now()
		} else {
			timestamp = resp.Timestamp
		}
	} else {
		timestamp = timestamppb.Now()
	}

	// Create statistic
	statistic := &statisticsv1.VideoStatistic{
		Id:           uuid.New().String(),
		VideoId:      videoID,
		StreamFormat: format.String(),
		Type:         statType,
		Timestamp:    timestamp,
		UserId:       userID,
	}

	// Save to file
	err := s.saveStatistic(statistic)
	if err != nil {
		return &mediav1.RecordLikeResponse{
			Success:      false,
			ErrorMessage: fmt.Sprintf("Failed to save statistic: %v", err),
		}, nil
	}

	return &mediav1.RecordLikeResponse{
		Success:   true,
		Statistic: statistic,
	}, nil
}

func (s *MediaService) GetVideoStatistics(ctx context.Context, req *mediav1.GetVideoStatisticsRequest) (*mediav1.GetVideoStatisticsResponse, error) {
	statistics, err := s.loadStatistics(req.VideoId)
	if err != nil {
		return &mediav1.GetVideoStatisticsResponse{
			Success:      false,
			ErrorMessage: fmt.Sprintf("Failed to load statistics: %v", err),
		}, nil
	}

	var likeCount, unlikeCount int64
	var lastUpdated *timestamppb.Timestamp

	for _, stat := range statistics {
		if req.StreamFormat != mediav1.StreamFormat_STREAM_FORMAT_UNSPECIFIED &&
			stat.StreamFormat != req.StreamFormat.String() {
			continue
		}

		switch stat.Type {
		case statisticsv1.StatisticType_STATISTIC_TYPE_LIKE:
			likeCount++
		case statisticsv1.StatisticType_STATISTIC_TYPE_UNLIKE:
			unlikeCount++
		}

		if lastUpdated == nil || stat.Timestamp.AsTime().After(lastUpdated.AsTime()) {
			lastUpdated = stat.Timestamp
		}
	}

	if lastUpdated == nil {
		lastUpdated = timestamppb.Now()
	}

	summary := &statisticsv1.VideoStatisticsSummary{
		VideoId:      req.VideoId,
		StreamFormat: req.StreamFormat.String(),
		LikeCount:    likeCount,
		UnlikeCount:  unlikeCount,
		LastUpdated:  lastUpdated,
	}

	return &mediav1.GetVideoStatisticsResponse{
		Summary: summary,
		Success: true,
	}, nil
}

func (s *MediaService) loadVideos() ([]VideoData, error) {
	videosFile := filepath.Join(s.dataDir, "videos.json")
	data, err := ioutil.ReadFile(videosFile)
	if err != nil {
		return nil, err
	}

	var videos []VideoData
	err = json.Unmarshal(data, &videos)
	return videos, err
}

func (s *MediaService) saveStatistic(stat *statisticsv1.VideoStatistic) error {
	statsFile := filepath.Join(s.dataDir, fmt.Sprintf("stats_%s.json", stat.VideoId))

	// Load existing statistics
	var stats []*statisticsv1.VideoStatistic
	if data, err := ioutil.ReadFile(statsFile); err == nil {
		json.Unmarshal(data, &stats)
	}

	// Add new statistic
	stats = append(stats, stat)

	// Save back to file
	data, err := json.MarshalIndent(stats, "", "  ")
	if err != nil {
		return err
	}

	return ioutil.WriteFile(statsFile, data, 0644)
}

func (s *MediaService) loadStatistics(videoID string) ([]*statisticsv1.VideoStatistic, error) {
	statsFile := filepath.Join(s.dataDir, fmt.Sprintf("stats_%s.json", videoID))
	data, err := ioutil.ReadFile(statsFile)
	if err != nil {
		if os.IsNotExist(err) {
			return []*statisticsv1.VideoStatistic{}, nil
		}
		return nil, err
	}

	var stats []*statisticsv1.VideoStatistic
	err = json.Unmarshal(data, &stats)
	return stats, err
}
