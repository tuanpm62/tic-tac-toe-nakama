package main

import (
	"context"
	"database/sql"
	"encoding/json"
	"fmt"
	"tic-tac-toe-nakama/api"

	"github.com/heroiclabs/nakama-common/runtime"
)

type nakamaRpcFunc func(context.Context, runtime.Logger, *sql.DB, runtime.NakamaModule, string) (string, error)

func rpcFindMatch() nakamaRpcFunc {
	return func(ctx context.Context, logger runtime.Logger, db *sql.DB, nk runtime.NakamaModule, payload string) (string, error) {
		_, ok := ctx.Value(runtime.RUNTIME_CTX_USER_ID).(string)
		if !ok {
			return "", errNoUserIdFound
		}

		request := &api.RpcFindMatchRequest{}
		if err := json.Unmarshal([]byte(payload), request); err != nil {
			return "", errUnmarshal
		}

		// If AI flag is set just create a brand-new match
		if request.Ai {
			matchID, err := nk.MatchCreate(ctx, moduleName, map[string]interface{}{
				"ai": true,
			})
			if err != nil {
				logger.Error("error create match: %v", err)
				return "", errInternalError
			}

			response, err := json.Marshal(&api.RpcFindMatchResponse{
				MatchIds: []string{matchID},
			})
			if err != nil {
				logger.Error("error marshaling response payload: %v", err.Error())
				return "", errInternalError
			}

			logger.Info("new AI match created: %v", matchID)

			return string(response), nil
		}

		maxSize := 1
		query := fmt.Sprintf("+label.open:1")

		matchIDs := make([]string, 0, 10)
		matches, err := nk.MatchList(ctx, 10, true, "", nil, &maxSize, query)
		if err != nil {
			logger.Error("error listing matches: %v", err)
			return "", errInternalError
		}
		if len(matches) > 0 {
			// There are one or more ongoing matches the user could join.
			for _, match := range matches {
				matchIDs = append(matchIDs, match.MatchId)
			}
		} else {
			// No available matches found, create a new one.
			matchID, err := nk.MatchCreate(ctx, moduleName, map[string]interface{}{})
			if err != nil {
				logger.Error("error creating match: %v", err)
				return "", errInternalError
			}
			matchIDs = append(matchIDs, matchID)
		}

		response, err := json.Marshal(&api.RpcFindMatchResponse{MatchIds: matchIDs})
		if err != nil {
			logger.Error("error marshaling response payload: %v", err.Error())
			return "", errMarshal
		}

		return string(response), nil
	}
}
