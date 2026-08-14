package black

import (
	"bufio"
	"bytes"
	"context"
	_ "embed"
	"slices"
	"strconv"
	"strings"

	"git.in.zhihu.com/ad-engine/tower/maga/model"
	plutusItem "git.in.zhihu.com/ad-engine/tower/maga/plutus/model/item"
)

const (
	bProductUID int64 = 1533205021875720
)

//nolint:gochecknoglobals
var BArea = []int64{110000, 310000, 440100}

func (b *BlackFilterLogic) checkProduct(_ context.Context, brq *BlackRequestParam, item *model.FrameItem) bool {
	_, ok := brq.ProductIDBlack[plutusItem.PlutusItem(item.GetBizItem().Pandora).IndexAd.GetProductID()]
	return !ok
}

func (b *BlackFilterLogic) IsBBlack(memberID int64, productUID int64, city int64) bool {
	if productUID != bProductUID {
		return false
	}
	if city != 0 {
		if slices.Contains(BArea, city) {
			return true
		}
	}
	if _, ok := b.bPuMember[memberID]; ok {
		return true
	}

	return false
}

func (b *BlackFilterLogic) isDeviceProductBlack(deviceBlackProductUID map[int64]struct{}, productUID int64) bool {
	if deviceBlackProductUID == nil {
		return false
	}
	_, ok := deviceBlackProductUID[productUID]
	return ok
}

func (b *BlackFilterLogic) deviceBlackProductUID(id string) map[int64]struct{} {
	if strings.ToUpper(id) == "335E7A27-B58F-4812-8936-7A136BBFDE4D" {
		return map[int64]struct{}{1533205021875720: {}}
	}
	return nil
}

//go:embed b_pu.txt
var bPUData []byte

func ParseBPU() map[int64]struct{} {

	bPuMember := make(map[int64]struct{})
	scanner := bufio.NewScanner(bytes.NewReader(bPUData))
	for scanner.Scan() {
		if id, e := strconv.ParseInt(scanner.Text(), 10, 64); e == nil {
			bPuMember[id] = struct{}{}
		}
	}
	return bPuMember
}
