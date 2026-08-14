package item

type RecallType int64

const (
	RecalltypeUnknown               RecallType = 0
	RecalltypeTag                   RecallType = 1
	RecalltypeItemcf                RecallType = 2
	RecalltypeNn                    RecallType = 3
	RecalltypeAls                   RecallType = 4
	RecalltypeHot                   RecallType = 5
	RecalltypeNew                   RecallType = 6
	RecalltypeCpm                   RecallType = 7
	RecalltypeBid                   RecallType = 8
	RecalltypeTwotower              RecallType = 9
	RecalltypeSwing                 RecallType = 10
	RecalltypeEmb                   RecallType = 11
	RecalltypeTerm                  RecallType = 12
	RecalltypeUsercf                RecallType = 13
	RecalltypeTagfollow             RecallType = 14
	RecalltypeTaglong               RecallType = 15
	RecalltypeTagreal               RecallType = 16
	RecalltypeFestival              RecallType = 17
	RecalltypeGraphembu2i           RecallType = 18
	RecalltypeGraphembi2i           RecallType = 19
	RecalltypeNnexposure            RecallType = 20
	RecalltypeIndustry              RecallType = 21
	RecalltypeTagzplus              RecallType = 22
	RecalltypeWhitelist             RecallType = 23
	RecalltypeNnseq                 RecallType = 24
	RecalltypeAllrecall             RecallType = 25
	RecalltypeColdnew               RecallType = 26
	RecalltypeCoreentitylong        RecallType = 27
	RecalltypeCoreentityrealtime    RecallType = 28
	RecalltypeCoreentityzplus       RecallType = 29
	RecalltypeTdm                   RecallType = 30
	RecalltypeCategoryl2            RecallType = 31
	RecalltypeTdmexposure           RecallType = 32
	RecalltypeAcquisition           RecallType = 33
	RecalltypeAuthentication        RecallType = 34
	RecalltypeOcpc                  RecallType = 35
	RecalltypeHighbudget            RecallType = 36
	RecalltypeDirectcontent         RecallType = 37
	RecalltypeMedia                 RecallType = 38
	RecalltypeNnallrecall           RecallType = 39
	RecalltypeValid                 RecallType = 40
	RecalltypeLtr                   RecallType = 41
	RecalltypeFeedre                RecallType = 42
	RecalltypeArticleemb            RecallType = 43
	RecalltypeAnswerindex           RecallType = 44
	RecalltypeAccurate              RecallType = 45
	RecalltypePhrase                RecallType = 46
	RecalltypeWide                  RecallType = 47
	RecalltypeTwotowerbid           RecallType = 48
	RecalltypeRelevanceemb          RecallType = 49
	RecalltypeRewrite               RecallType = 50
	RecalltypeBackup                RecallType = 51
	RecalltypeMajor                 RecallType = 52
	RecalltypeLocating              RecallType = 53
	RecalltypeMatchall              RecallType = 54
	RecalltypeQuery2item            RecallType = 55
	RecalltypeNextarticleemb        RecallType = 56
	RecalltypeArticlesim            RecallType = 57
	RecalltypeNextanswerindex       RecallType = 58
	RecalltypeAnswersim             RecallType = 59
	RecalltypeSim                   RecallType = 60
	RecalltypeTwotowerfea           RecallType = 61
	RecalltypeTwotowerfealoss       RecallType = 62
	RecalltypeThemeindex            RecallType = 63
	RecalltypeThemematch            RecallType = 64
	RecalltypeThemerewrite          RecallType = 65
	RecalltypeQueryrewrite          RecallType = 66
	RecalltypeCachequeryrewrite     RecallType = 67
	RecalltypeTarget                RecallType = 68
	RecalltypeDssmPrerank           RecallType = 69
	RecalltypeNextcontinuousdeliver RecallType = 102
	RecalltypeProductwords          RecallType = 103
	RecalltypeSecondbrushes         RecallType = 104
)

func (p RecallType) String() string {
	switch p {
	case RecalltypeUnknown:
		return "Unknown"
	case RecalltypeTag:
		return "Tag"
	case RecalltypeItemcf:
		return "ItemCf"
	case RecalltypeNn:
		return "NN"
	case RecalltypeAls:
		return "ALS"
	case RecalltypeHot:
		return "Hot"
	case RecalltypeNew:
		return "New"
	case RecalltypeCpm:
		return "Cpm"
	case RecalltypeBid:
		return "Bid"
	case RecalltypeTwotower:
		return "TwoTower"
	case RecalltypeSwing:
		return "Swing"
	case RecalltypeEmb:
		return "Emb"
	case RecalltypeTerm:
		return "Term"
	case RecalltypeUsercf:
		return "UserCf"
	case RecalltypeTagfollow:
		return "TagFollow"
	case RecalltypeTaglong:
		return "TagLong"
	case RecalltypeTagreal:
		return "TagReal"
	case RecalltypeFestival:
		return "Festival"
	case RecalltypeGraphembu2i:
		return "GraphEmbU2I"
	case RecalltypeGraphembi2i:
		return "GraphEmbI2I"
	case RecalltypeNnexposure:
		return "NNExposure"
	case RecalltypeIndustry:
		return "Industry"
	case RecalltypeTagzplus:
		return "TagZplus"
	case RecalltypeWhitelist:
		return "WhiteList"
	case RecalltypeNnseq:
		return "NNSeq"
	case RecalltypeAllrecall:
		return "AllRecall"
	case RecalltypeColdnew:
		return "ColdNew"
	case RecalltypeCoreentitylong:
		return "CoreEntityLong"
	case RecalltypeCoreentityrealtime:
		return "CoreEntityRealtime"
	case RecalltypeCoreentityzplus:
		return "CoreEntityZplus"
	case RecalltypeTdm:
		return "TDM"
	case RecalltypeCategoryl2:
		return "Categoryl2"
	case RecalltypeTdmexposure:
		return "TDMExposure"
	case RecalltypeAcquisition:
		return "Acquisition"
	case RecalltypeAuthentication:
		return "Authentication"
	case RecalltypeOcpc:
		return "Ocpc"
	case RecalltypeHighbudget:
		return "HighBudget"
	case RecalltypeDirectcontent:
		return "DirectContent"
	case RecalltypeMedia:
		return "Media"
	case RecalltypeNnallrecall:
		return "NNAllRecall"
	case RecalltypeValid:
		return "Valid"
	case RecalltypeLtr:
		return "Ltr"
	case RecalltypeFeedre:
		return "Feedre"
	case RecalltypeArticleemb:
		return "ArticleEmb"
	case RecalltypeAnswerindex:
		return "AnswerIndex"
	case RecalltypeAccurate:
		return "Accurate"
	case RecalltypePhrase:
		return "Phrase"
	case RecalltypeWide:
		return "Wide"
	case RecalltypeTwotowerbid:
		return "TwoTowerBid"
	case RecalltypeRelevanceemb:
		return "RelevanceEmb"
	case RecalltypeRewrite:
		return "Rewrite"
	case RecalltypeBackup:
		return "BackUp"
	case RecalltypeMajor:
		return "Major"
	case RecalltypeLocating:
		return "Locating"
	case RecalltypeMatchall:
		return "MatchALL"
	case RecalltypeQuery2item:
		return "Query2Item"
	case RecalltypeNextarticleemb:
		return "NextArticleEmb"
	case RecalltypeArticlesim:
		return "ArticleSim"
	case RecalltypeNextanswerindex:
		return "NextAnswerIndex"
	case RecalltypeAnswersim:
		return "AnswerSim"
	case RecalltypeSim:
		return "Sim"
	case RecalltypeTwotowerfea:
		return "TwoTowerFea"
	case RecalltypeTwotowerfealoss:
		return "TwoTowerFeaLoss"
	case RecalltypeThemeindex:
		return "ThemeIndex"
	case RecalltypeThemematch:
		return "ThemeMatch"
	case RecalltypeThemerewrite:
		return "ThemeRewrite"
	case RecalltypeQueryrewrite:
		return "QueryRewrite"
	case RecalltypeNextcontinuousdeliver:
		return "NextContinuousDeliver"
	case RecalltypeCachequeryrewrite:
		return "CacheQueryRewrite"
	case RecalltypeTarget:
		return "Target"
	case RecalltypeProductwords:
		return "ProductWords"
	case RecalltypeSecondbrushes:
		return "SecondBrushes"
	case RecalltypeDssmPrerank:
		return "DssmPrerank"
	}
	return "<UNSET>"
}

func RecallTypeFromString(s string) RecallType {
	switch s {
	case "Tag":
		return RecalltypeTag
	case "ItemCf":
		return RecalltypeItemcf
	case "NN":
		return RecalltypeNn
	case "ALS":
		return RecalltypeAls
	case "Hot":
		return RecalltypeHot
	case "New":
		return RecalltypeNew
	case "Cpm":
		return RecalltypeCpm
	case "Bid":
		return RecalltypeBid
	case "TwoTower":
		return RecalltypeTwotower
	case "Swing":
		return RecalltypeSwing
	case "Emb":
		return RecalltypeEmb
	case "Term":
		return RecalltypeTerm
	case "UserCf":
		return RecalltypeUsercf
	case "TagFollow":
		return RecalltypeTagfollow
	case "TagLong":
		return RecalltypeTaglong
	case "TagReal":
		return RecalltypeTagreal
	case "Festival":
		return RecalltypeFestival
	case "GraphEmbU2I":
		return RecalltypeGraphembu2i
	case "GraphEmbI2I":
		return RecalltypeGraphembi2i
	case "NNExposure":
		return RecalltypeNnexposure
	case "Industry":
		return RecalltypeIndustry
	case "TagZplus":
		return RecalltypeTagzplus
	case "WhiteList":
		return RecalltypeWhitelist
	case "NNSeq":
		return RecalltypeNnseq
	case "AllRecall":
		return RecalltypeAllrecall
	case "ColdNew":
		return RecalltypeColdnew
	case "CoreEntityLong":
		return RecalltypeCoreentitylong
	case "CoreEntityRealtime":
		return RecalltypeCoreentityrealtime
	case "CoreEntityZplus":
		return RecalltypeCoreentityzplus
	case "TDM":
		return RecalltypeTdm
	case "Categoryl2":
		return RecalltypeCategoryl2
	case "TDMExposure":
		return RecalltypeTdmexposure
	case "Acquisition":
		return RecalltypeAcquisition
	case "Authentication":
		return RecalltypeAuthentication
	case "Ocpc":
		return RecalltypeOcpc
	case "HighBudget":
		return RecalltypeHighbudget
	case "DirectContent":
		return RecalltypeDirectcontent
	case "Media":
		return RecalltypeMedia
	case "NNAllRecall":
		return RecalltypeNnallrecall
	case "Valid":
		return RecalltypeValid
	case "Ltr":
		return RecalltypeLtr
	case "Feedre":
		return RecalltypeFeedre
	case "ArticleEmb":
		return RecalltypeArticleemb
	case "AnswerIndex":
		return RecalltypeAnswerindex
	case "Accurate":
		return RecalltypeAccurate
	case "Phrase":
		return RecalltypePhrase
	case "Wide":
		return RecalltypeWide
	case "TwoTowerBid":
		return RecalltypeTwotowerbid
	case "RelevanceEmb":
		return RecalltypeRelevanceemb
	case "Rewrite":
		return RecalltypeRewrite
	case "BackUp":
		return RecalltypeBackup
	case "Major":
		return RecalltypeMajor
	case "Locating":
		return RecalltypeLocating
	case "MatchALL":
		return RecalltypeMatchall
	case "Query2Item":
		return RecalltypeQuery2item
	case "NextArticleEmb":
		return RecalltypeNextarticleemb
	case "ArticleSim":
		return RecalltypeArticlesim
	case "NextAnswerIndex":
		return RecalltypeNextanswerindex
	case "AnswerSim":
		return RecalltypeAnswersim
	case "Sim":
		return RecalltypeSim
	case "TwoTowerFea":
		return RecalltypeTwotowerfea
	case "TwoTowerFeaLoss":
		return RecalltypeTwotowerfealoss
	case "ThemeIndex":
		return RecalltypeThemeindex
	case "ThemeMatch":
		return RecalltypeThemematch
	case "ThemeRewrite":
		return RecalltypeThemerewrite
	case "QueryRewrite":
		return RecalltypeQueryrewrite
	case "Target":
		return RecalltypeTarget

	case "NextContinuousDeliver":
		return RecalltypeNextcontinuousdeliver
	case "ProductWords":
		return RecalltypeProductwords
	case "SecondBrushes":
		return RecalltypeSecondbrushes
	case "DssmPrerank":
		return RecalltypeDssmPrerank
	}
	return RecalltypeUnknown
}

func MinRecallTypes(recallTypes []RecallType) RecallType {
	if len(recallTypes) == 0 {

		return RecalltypeUnknown
	}
	minValue := recallTypes[0]
	for _, val := range recallTypes[1:] {
		if val < minValue {
			minValue = val
		}
	}
	return minValue
}

func MinRecallType(a, b RecallType) RecallType {
	if a < b {
		return a
	}
	return b
}
