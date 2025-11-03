package xutil

import (
	"github.com/samber/lo"
	"github.com/shopspring/decimal"
	"golang.org/x/net/context"
)

type AmountAvgItems struct {
	Uid    string  `json:"uid"`    // 唯一id
	Amount float64 `json:"amount"` // 金额
	Count  uint32  `json:"count"`  // 数量
}

type FeeAvgHelper struct {
	Items       []AmountAvgItems `json:"items"`        // 商品列表
	DiscountFee float64          `json:"discount_fee"` // 优惠金额
}

type UidAvgAmount struct {
	Uid                string    `json:"uid"`                   // 唯一id
	AvgDiscountFee     float64   `json:"avg_discount_fee"`      // 商品均摊金额 count * amount
	AvgDiscountFeeList []float64 `json:"avg_discount_fee_list"` // 均摊优惠费用，该费用为每一份数量的费用
}

func (f *FeeAvgHelper) FeeAvg(ctx context.Context) []*UidAvgAmount {
	uidAvgFeeList := make([]*UidAvgAmount, 0, len(f.Items))
Loop:
	if f.DiscountFee == 0 {
		for _, item := range f.Items {
			var avgDiscountFeeList = make([]float64, item.Count)
			uidAvgFeeList = append(uidAvgFeeList, &UidAvgAmount{
				Uid:                item.Uid,
				AvgDiscountFee:     0,
				AvgDiscountFeeList: avgDiscountFeeList,
			})
		}

		return uidAvgFeeList
	}
	var totalFee decimal.Decimal
	for _, item := range f.Items {
		count := decimal.NewFromInt32(int32(item.Count))
		amount := decimal.NewFromFloat(item.Amount)
		totalFee = totalFee.Add(amount.Mul(count))
	}
	if totalFee.IsZero() {
		f.DiscountFee = 0
		goto Loop
	}

	discountFee := decimal.NewFromFloat(f.DiscountFee)
	for _, item := range f.Items {
		if item.Count == 0 {
			uidAvgFeeList = append(uidAvgFeeList, &UidAvgAmount{
				Uid:                item.Uid,
				AvgDiscountFee:     0,
				AvgDiscountFeeList: make([]float64, item.Count),
			})
			continue
		}

		count := decimal.NewFromInt32(int32(item.Count))
		amount := decimal.NewFromFloat(item.Amount)
		total := amount.Mul(count)
		dPercent := decimal.Zero
		if !totalFee.IsZero() {
			dPercent = total.Div(totalFee)
		}
		percent := decimal.NewFromInt(1).Sub(dPercent)
		avgDiscountFee := discountFee.Sub(discountFee.Mul(percent))

		itemAvgDiscountFee := avgDiscountFee.Round(2).InexactFloat64()
		fAvgDiscountFee := avgDiscountFee.Round(2).InexactFloat64()

		totalFee = totalFee.Sub(total)
		discountFee = discountFee.Sub(decimal.NewFromFloat(fAvgDiscountFee))

		uidAvgFeeList = append(uidAvgFeeList, &UidAvgAmount{
			Uid:                item.Uid,
			AvgDiscountFee:     itemAvgDiscountFee,
			AvgDiscountFeeList: f.CountAvgFee(ctx, item.Count, itemAvgDiscountFee),
		})
	}

	return uidAvgFeeList
}

func (f *FeeAvgHelper) MapUidFeeAvg(ctx context.Context) map[string]*UidAvgAmount {
	return lo.KeyBy(f.FeeAvg(ctx), func(item *UidAvgAmount) string {
		return item.Uid
	})
}

func (f *FeeAvgHelper) CountAvgFee(_ context.Context, count uint32, fee float64) []float64 {
	if fee == 0 || count == 0 {
		return make([]float64, count)
	}

	var avgFeeList []float64
	dFee := decimal.NewFromFloat(fee)
	for ; count >= 1; count-- {
		dCount := decimal.NewFromInt32(int32(count))
		dPercent := decimal.NewFromInt(1).Div(dCount)
		percent := decimal.NewFromInt(1).Sub(dPercent)
		dAvgFee := dFee.Sub(dFee.Mul(percent))
		fAvgFee := dAvgFee.Round(2).InexactFloat64()
		dFee = dFee.Sub(decimal.NewFromFloat(fAvgFee))

		avgFeeList = append(avgFeeList, fAvgFee)
	}

	return avgFeeList
}
