const fs = require('fs');
const path = require('path');

function parseArgs() {
  const args = process.argv.slice(2);
  const config = {
    sourceDir: 'src',
    targetDir: 'abi',
    filterTypes: []
  };

  for (let i = 0; i < args.length; i++) {
    const arg = args[i];
    if (arg.startsWith('--source=')) {
      const value = arg.split('=')[1];
      if (value && value.trim() !== '') {
        config.sourceDir = value;
      }
    } else if (arg.startsWith('--target=')) {
      const value = arg.split('=')[1];
      if (value && value.trim() !== '') {
        config.targetDir = value;
      }
    } else if (arg.startsWith('--filter=')) {
      const value = arg.split('=')[1];
      if (value && value.trim() !== '') {
        const types = value.split(',');
        config.filterTypes = types.map(t => t.trim().toLowerCase());
      }
    } else if (arg === '--help' || arg === '-h') {
      printHelp();
      process.exit(0);
    }
  }

  return config;
}

// 打印帮助信息
function printHelp() {
  const usage = `Usage: node extract-abi.js [options]
  
Options:
  -s, --source=DIR     Source directory containing Solidity files (default: src)
  -t, --target=DIR     Target directory for ABI files (default: abi)
  -f, --filter=TYPE    Filter ABI by type(s), comma-separated
                        Available types: function, event, error, constructor, fallback, receive
  -h, --help           Show this help message

Examples:
  # Extract all ABI entries (default)
  node extract-abi.js

  # Extract only functions
  node extract-abi.js --filter=function

  # Extract functions and events
  node extract-abi.js --filter=function,event

  # Extract events and errors
  node extract-abi.js --filter=event,error

  # Extract constructors and fallback functions
  node extract-abi.js --filter=constructor,fallback`;

  console.log(usage);
}

// 读取并解析 JSON 文件
function readJsonFile(filePath) {
  try {
    const content = fs.readFileSync(filePath, 'utf8');
    return JSON.parse(content);
  } catch (error) {
    console.error(`Error reading ${filePath}:`, error.message);
    return null;
  }
}

// 过滤 ABI
function filterABI(abi, filterTypes) {
  if (filterTypes.length === 0) {
    return abi;
  }

  return abi.filter(item => {
    const type = item.type ? item.type.toLowerCase() : '';
    return filterTypes.includes(type);
  });
}

// 主函数
function main() {
  const config = parseArgs();
  const sourceDir = path.resolve(config.sourceDir);
  const targetDir = path.resolve(config.targetDir);
  const outDir = path.resolve(config.sourceDir, '..', 'out');

  // 获取相对路径用于显示
  const cwd = process.cwd();
  const getRelativePath = (absolutePath) => {
    try {
      return path.relative(cwd, absolutePath);
    } catch {
      return absolutePath;
    }
  };

  // 记录开始时间
  const startTime = Date.now();

  console.log('');
  console.log('Generating abi files...');
  console.log(`From: ${getRelativePath(outDir)}`);
  console.log(`To: ${getRelativePath(targetDir)}`);
  console.log('');

  // 检查源目录是否存在
  if (!fs.existsSync(sourceDir)) {
    console.error('❌ Error: Source directory does not exist');
    console.error(`   Path: ${getRelativePath(sourceDir)}`);
    process.exit(1);
  }

  // 检查 out 目录是否存在
  if (!fs.existsSync(outDir)) {
    console.error('❌ Error: Build output directory does not exist');
    console.error(`   Path: ${getRelativePath(outDir)}`);
    console.error('');
    console.error('💡 Please run "forge build" first to compile the contracts');
    process.exit(1);
  }

  // 创建目标目录
  if (!fs.existsSync(targetDir)) {
    fs.mkdirSync(targetDir, { recursive: true });
  }

  // 读取源目录中的所有 .sol 文件
  const solFiles = fs.readdirSync(sourceDir).filter(file => file.endsWith('.sol'));

  if (solFiles.length === 0) {
    console.log('⚠️  No Solidity files found in source directory');
    return;
  }

  let processedCount = 0;
  let errorCount = 0;

  // 处理每个合约文件
  for (const solFile of solFiles) {
    const contractName = path.basename(solFile, '.sol');
    const jsonPath = path.join(outDir, solFile, `${contractName}.json`);

    console.log(solFile);

    if (!fs.existsSync(jsonPath)) {
      console.error('   ❌ Compiled JSON file not found');
      errorCount++;
      continue;
    }

    const contractJson = readJsonFile(jsonPath);
    if (!contractJson || !contractJson.abi) {
      console.error('   ❌ Invalid contract JSON or missing ABI');
      errorCount++;
      continue;
    }

    // 过滤 ABI
    const filteredABI = filterABI(contractJson.abi, config.filterTypes);

    // 生成输出文件名
    const outputFileName = `${contractName}.json`;
    const outputPath = path.join(targetDir, outputFileName);

    // 写入文件
    fs.writeFileSync(outputPath, JSON.stringify(filteredABI, null, 2), 'utf8');
    processedCount++;
  }

  // 计算用时
  const endTime = Date.now();
  const duration = ((endTime - startTime) / 1000).toFixed(2);

  console.log(`\n✅ Generated ${processedCount} ABI file(s) in ${duration}s`);
}

main();