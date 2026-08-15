package core

import "context"

type BatchRequest struct {
	Requests []Request `json:"requests"`
}

type BatchResponse struct {
	Results []Response `json:"results"`
}

func (s *Service) RunBatch(ctx context.Context, batch BatchRequest) (BatchResponse, error) {
	if err := ctx.Err(); err != nil {
		return BatchResponse{}, err
	}

	results := make([]Response, 0, len(batch.Requests))
	for _, request := range batch.Requests {
		response, err := s.Run(ctx, request)
		if err != nil {
			return BatchResponse{}, err
		}
		results = append(results, response)
	}
	return BatchResponse{Results: results}, nil
}
