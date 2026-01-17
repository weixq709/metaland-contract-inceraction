// SPDX-License-Identifier: UNLICENSED
pragma solidity ^0.8.13;

import {Script, console, VmSafe} from "forge-std/Script.sol";

contract BinaryScript is Script {

    function run() external {
        string memory projectRoot = vm.projectRoot();
        string memory outputDir = string.concat(projectRoot, "/bytecodes");

        console.log("Generating binary files...");
        // 清空输出目录（如果存在）
        if (vm.exists(outputDir)) {
            VmSafe.DirEntry[] memory dirEntries = vm.readDir(outputDir);
            for (uint256 i = 0; i < dirEntries.length; i++) {
                vm.removeFile(dirEntries[i].path);
            }
            console.log("Cache files have been cleared");
        }

        // 创建输出目录
        vm.createDir(outputDir, true);

        // 获取所有合约文件
        VmSafe.DirEntry[] memory entries = vm.readDir("src");

        console.log("==================== Contracts ====================");
        for (uint256 i = 0; i < entries.length; i++) {
            string memory file = entries[i].path;

            // 检查是否是 .sol 文件
            if (!endsWith(file, ".sol")) {
                continue;
            }

            // 提取合约名（去掉 .sol 扩展名）
            string memory contractName = extractContractName(file);

            bool success = extractBytecode(contractName, outputDir);
            if (!success) {
                console.log("Failed to extract bytecode for contract: %s", contractName);
                break;
            }
            console.log("  %s", contractName);
        }
    }

    function extractBytecode(string memory contractName, string memory outputDir) internal returns (bool) {
        // 读取编译后的 JSON 文件
        string memory jsonPath = string.concat(
            "out/",
            contractName,
            ".sol/",
            contractName,
            ".json"
        );

        if (!vm.exists(jsonPath)) {
            console.log("  Error: Contract JSON not found at: %s", jsonPath);
            console.log("  Please ensure the contract has been compiled with 'forge build'");
            return false;
        }

        string memory jsonContent = vm.readFile(jsonPath);

        // 从 JSON 字符串中提取字节码
        string memory bytecode = extractBytecodeFromJson(jsonContent, "\"bytecode\":{\"object\":\"");
        string memory deployedBytecode = extractBytecodeFromJson(jsonContent, "\"deployedBytecode\":{\"object\":\"");

        // 检查字节码是否为空
        if (bytes(bytecode).length == 0) {
            console.log("  Error: Failed to extract deployment bytecode");
            return false;
        }

        if (bytes(deployedBytecode).length == 0) {
            console.log("  Error: Failed to extract runtime bytecode");
            return false;
        }

        // 保存字节码文件
        vm.writeFile(
            string.concat(outputDir, "/", contractName, ".bin"),
            bytecode
        );

        vm.writeFile(
            string.concat(outputDir, "/", contractName, "-runtime.bin"),
            deployedBytecode
        );

        return true;
    }

    // 从 JSON 字符串中提取字节码
    function extractBytecodeFromJson(string memory json, string memory prefix) internal pure returns (string memory) {
        bytes memory jsonBytes = bytes(json);
        bytes memory prefixBytes = bytes(prefix);

        // 查找前缀位置
        uint256 startIndex = 0;
        bool found = false;
        for (uint256 i = 0; i <= jsonBytes.length - prefixBytes.length; i++) {
            bool isMatch = true;
            for (uint256 j = 0; j < prefixBytes.length; j++) {
                if (jsonBytes[i + j] != prefixBytes[j]) {
                    isMatch = false;
                    break;
                }
            }
            if (isMatch) {
                startIndex = i + prefixBytes.length;
                found = true;
                break;
            }
        }

        if (!found) {
            return "";
        }

        // 查找结束引号位置
        uint256 endIndex = startIndex;
        for (uint256 i = startIndex; i < jsonBytes.length; i++) {
            if (jsonBytes[i] == '"') {
                endIndex = i;
                break;
            }
        }

        // 提取字节码（去掉 0x 前缀）
        if (endIndex > startIndex + 2) {
            bytes memory result = new bytes(endIndex - startIndex - 2);
            for (uint256 i = 0; i < endIndex - startIndex - 2; i++) {
                result[i] = jsonBytes[startIndex + 2 + i];
            }
            return string(result);
        }

        return "";
    }

    // 辅助函数：检查字符串是否以指定后缀结尾
    function endsWith(string memory str, string memory suffix) internal pure returns (bool) {
        bytes memory strBytes = bytes(str);
        bytes memory suffixBytes = bytes(suffix);

        if (suffixBytes.length > strBytes.length) {
            return false;
        }

        uint256 strLength = strBytes.length;
        uint256 suffixLength = suffixBytes.length;

        for (uint256 i = 0; i < suffixLength; i++) {
            if (strBytes[strLength - suffixLength + i] != suffixBytes[i]) {
                return false;
            }
        }

        return true;
    }

    // 辅助函数：从文件路径中提取合约名
    function extractContractName(string memory filePath) internal pure returns (string memory) {
        bytes memory pathBytes = bytes(filePath);
        uint256 length = pathBytes.length;

        // 找到最后一个斜杠的位置
        uint256 lastSlash = 0;
        for (uint256 i = 0; i < length; i++) {
            if (pathBytes[i] == "/" || pathBytes[i] == "\\") {
                lastSlash = i + 1;
            }
        }

        // 找到最后一个点的位置（.sol 扩展名）
        uint256 lastDot = length;
        for (uint256 i = lastSlash; i < length; i++) {
            if (pathBytes[i] == ".") {
                lastDot = i;
                break;
            }
        }

        // 提取合约名
        bytes memory contractNameBytes = new bytes(lastDot - lastSlash);
        for (uint256 i = 0; i < lastDot - lastSlash; i++) {
            contractNameBytes[i] = pathBytes[lastSlash + i];
        }

        return string(contractNameBytes);
    }
}