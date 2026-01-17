const fs = require("fs");
const path = require("path");
const { exec } = require('child_process');

const DEFAULT_SOURCE_DIR = "src";
const DEFAULT_BIN_DIR = "bin";

main();

// forge inspect <contractName> bytecode > <ContractName>.bin
async function main() {
    const args = process.argv.slice(2);

    const config = {
        sourceDir: DEFAULT_SOURCE_DIR,
        binDir: DEFAULT_BIN_DIR
    }

    for (let i = 0; i < args.length; i ++) {
        const arg = args[i].split("=").filter(item => item.trim() !== "");
        if (arg.length === 0) {
            continue
        }
        const argName = args[0];
        const argValue = arg.length > 1 ? args[1] : undefined;

        if (argValue) {
            config[argName] = argValue;
        }
    }

    const sourceFilePath = path.resolve(process.cwd(), config.sourceDir);
    const binFilePath = path.resolve(process.cwd(), config.binDir);

    // 判断源文件是否存在
    if (!fs.existsSync(sourceFilePath)) {
        throw new Error("The source path does not exists: " + sourceFilePath);
    }

    // 判断源文件是否为目录
    if (!fs.statSync(sourceFilePath).isDirectory()) {
        throw new Error("The source path must be directory");
    }

    // 如果bin目录存在，清空目录
    if (fs.existsSync(binFilePath)) {
        const binFiles = fs.readdirSync(binFilePath);
        for (const file of binFiles) {
            const filePath = path.join(binFilePath, file);
            const stat = fs.statSync(filePath);
            if (stat.isDirectory()) {
                fs.rmSync(filePath, { recursive: true, force: true });
            } else {
                try {
                    fs.unlinkSync(filePath);
                } catch (error) {
                    throw error;
                }
            }
        }
    }

    // 创建bin目录
    fs.mkdirSync(binFilePath, { recursive: true });

    // 读取src目录下所有合约文件名
    const sourceFiles = fs.readdirSync(sourceFilePath, { withFileTypes: true });
    const contractFiles = sourceFiles.filter(file => file.name.endsWith('.sol'));

    if (contractFiles.length === 0) {
        console.log("Warning: No Solidity files found in source directory");
        return;
    }

    for (const file of contractFiles) {
        const fileName = file.name;
        const contractName = path.basename(fileName, '.sol');
        const outputFileName = `${contractName}.bin`;
        const outputFilePath = path.join(binFilePath, outputFileName);

        console.log(fileName);
        const bytecode = await generateBinary(contractName);
        fs.writeFileSync(outputFilePath, bytecode, 'utf8');
    }

    console.log(`Generated ${contractFiles.length} binary file(s)`);
}

async function generateBinary(contractName) {
    return new Promise((resolve, reject) => {
        const command = `forge inspect ${contractName} bytecode`;
        exec(command, { cwd: process.cwd() }, (error, stdout, stderr) => {
            if (error) {
                reject(new Error(`Failed to extract bytecode: ${error.message}`));
                return;
            }

            if (stderr) {
                reject(new Error(stderr));
                return;
            }

            // 去掉 0x 前缀
            let bytecode = stdout.trim();
            if (bytecode.startsWith("0x")) {
                bytecode = bytecode.substring(2);
            }

            resolve(bytecode);
        });
    });
}