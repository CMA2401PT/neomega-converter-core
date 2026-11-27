package conversiondata

import (
	"io/fs"
	"neomega-blocks/blockconv"
)

// Java2BedrockBlockCvt 装配 Java 默认属性、单向哈希映射及 Bedrock 目标索引。
func (l *Loader) Java2BedrockBlockCvt() (*blockconv.BlockConverter, error) {
	return l.java2BedrockBlockCvtCache.get(func() (*blockconv.BlockConverter, error) {
		canon, err := l.JavaDefaults()
		if err != nil {
			return nil, err
		}
		target, err := l.bedrockTarget()
		if err != nil {
			return nil, err
		}
		data, err := fs.ReadFile(l.files, "java_hash_to_bedrock_hash.bin")
		if err != nil {
			return nil, err
		}
		return blockconv.NewBlockConverter(data, canon, target)
	})
}

// Bedrock2JavaBlockCvt 装配 Bedrock 默认属性、单向哈希映射及 Java 目标索引。
func (l *Loader) Bedrock2JavaBlockCvt() (*blockconv.BlockConverter, error) {
	return l.bedrock2JavaBlockCvtCache.get(func() (*blockconv.BlockConverter, error) {
		canon, err := l.bedrockDefaults()
		if err != nil {
			return nil, err
		}
		target, err := l.javaTarget()
		if err != nil {
			return nil, err
		}
		data, err := fs.ReadFile(l.files, "bedrock_hash_to_java_hash.bin")
		if err != nil {
			return nil, err
		}
		return blockconv.NewBlockConverter(data, canon, target)
	})
}

// BedrockToJavaBlocks 为历史 Bedrock 输入组合同侧升级与跨侧转换。
func (l *Loader) BedrockToJavaBlocks() (*BedrockToJavaBlocks, error) {
	return l.bedrockToJavaBlocksCache.get(func() (*BedrockToJavaBlocks, error) {
		canon, err := l.bedrockDefaults()
		if err != nil {
			return nil, err
		}
		target, err := l.bedrockTarget()
		if err != nil {
			return nil, err
		}
		history, err := fs.ReadFile(l.files, "bedrock_block_upgrades.bin")
		if err != nil {
			return nil, err
		}
		updater, err := blockconv.NewBlockUpdater(history, target, canon)
		if err != nil {
			return nil, err
		}
		toJava, err := l.Bedrock2JavaBlockCvt()
		if err != nil {
			return nil, err
		}
		return &BedrockToJavaBlocks{
			Updater:              updater,
			Bedrock2JavaBlockCvt: toJava,
		}, nil
	})
}

// Waterlogged 装配邻接修复器使用的 Java 单层状态和旧状态映射。
func (l *Loader) Waterlogged() (*blockconv.WaterloggedStates, error) {
	return l.waterloggedCache.get(func() (*blockconv.WaterloggedStates, error) {
		states, err := fs.ReadFile(l.files, "java_states.list")
		if err != nil {
			return nil, err
		}
		compat, err := fs.ReadFile(l.files, "java_compatibility.list")
		if err != nil {
			return nil, err
		}
		return blockconv.NewWaterloggedStates(states, compat), nil
	})
}
