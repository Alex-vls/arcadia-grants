// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "@openzeppelin/contracts/access/Ownable.sol";
import "@openzeppelin/contracts/security/ReentrancyGuard.sol";
import "@openzeppelin/contracts/utils/Strings.sol";

/**
 * @title ArcadiaDistribution
 * @dev Smart contract for automatic fund distribution from treasury wallet
 * @author VELES EMPIRE
 */
contract ArcadiaDistribution is Ownable, ReentrancyGuard {
    using Strings for uint256;

    // Structs
    struct Distribution {
        uint256 id;
        uint256 grantId;
        address recipient;
        uint256 amount;
        uint256 charityAmount;
        uint256 timestamp;
        bool executed;
        string transactionHash;
    }

    struct TreasuryWallet {
        address wallet;
        uint256 balance;
        uint256 lastDistribution;
        bool active;
        uint256 dailyLimit;
        uint256 monthlyLimit;
        uint256 dailyUsed;
        uint256 monthlyUsed;
    }

    struct DistributionBatch {
        uint256 batchId;
        uint256[] grantIds;
        uint256 totalAmount;
        uint256 totalCharityAmount;
        uint256 timestamp;
        bool executed;
        string batchHash;
    }

    // State variables
    mapping(uint256 => Distribution) public distributions;
    mapping(address => TreasuryWallet) public treasuryWallets;
    mapping(uint256 => DistributionBatch) public distributionBatches;
    mapping(address => uint256[]) public recipientDistributions;
    
    uint256 public totalDistributions;
    uint256 public totalDistributed;
    uint256 public totalCharityAmount;
    uint256 public charityFee = 250; // 2.5% (250 basis points)
    uint256 public constant FEE_DENOMINATOR = 10000;
    
    address public grantsContract;
    address public charityWallet;
    address public mainTreasuryWallet;
    
    uint256 public minDistributionAmount = 0.1 ether; // 0.1 ACD
    uint256 public maxDistributionAmount = 1000 ether; // 1000 ACD
    uint256 public defaultDailyLimit = 10000 ether; // 10,000 ACD
    uint256 public defaultMonthlyLimit = 100000 ether; // 100,000 ACD
    
    bool public paused = false;

    // Events
    event DistributionExecuted(
        uint256 indexed distributionId,
        uint256 indexed grantId,
        address indexed recipient,
        uint256 amount,
        uint256 charityAmount
    );
    
    event TreasuryWalletAdded(
        address indexed wallet,
        uint256 dailyLimit,
        uint256 monthlyLimit
    );
    
    event TreasuryWalletUpdated(
        address indexed wallet,
        uint256 dailyLimit,
        uint256 monthlyLimit
    );
    
    event DistributionBatchCreated(
        uint256 indexed batchId,
        uint256[] grantIds,
        uint256 totalAmount
    );
    
    event DistributionBatchExecuted(
        uint256 indexed batchId,
        uint256 totalAmount,
        uint256 totalCharityAmount
    );
    
    event CharityFeePaid(
        uint256 indexed distributionId,
        uint256 amount
    );
    
    event LimitsUpdated(
        address indexed wallet,
        uint256 dailyLimit,
        uint256 monthlyLimit
    );

    // Modifiers
    modifier whenNotPaused() {
        require(!paused, "Contract is paused");
        _;
    }

    modifier onlyGrantsContract() {
        require(
            msg.sender == grantsContract,
            "Only grants contract can call this function"
        );
        _;
    }

    modifier onlyTreasuryWallet() {
        require(
            treasuryWallets[msg.sender].active,
            "Only treasury wallet can call this function"
        );
        _;
    }

    modifier distributionExists(uint256 distributionId) {
        require(
            distributions[distributionId].timestamp != 0,
            "Distribution does not exist"
        );
        _;
    }

    modifier distributionNotExecuted(uint256 distributionId) {
        require(
            !distributions[distributionId].executed,
            "Distribution already executed"
        );
        _;
    }

    constructor(address _grantsContract, address _charityWallet) Ownable(msg.sender) {
        require(_grantsContract != address(0), "Invalid grants contract");
        require(_charityWallet != address(0), "Invalid charity wallet");
        
        grantsContract = _grantsContract;
        charityWallet = _charityWallet;
    }

    /**
     * @dev Execute distribution for a grant
     * @param grantId ID of the grant
     * @param recipient Address of the recipient
     * @param amount Amount to distribute
     */
    function executeDistribution(
        uint256 grantId,
        address recipient,
        uint256 amount
    ) external onlyGrantsContract whenNotPaused returns (uint256) {
        require(recipient != address(0), "Invalid recipient");
        require(amount >= minDistributionAmount, "Amount too small");
        require(amount <= maxDistributionAmount, "Amount too large");
        
        uint256 charityAmount = (amount * charityFee) / FEE_DENOMINATOR;
        uint256 distributionAmount = amount - charityAmount;
        
        totalDistributions++;
        uint256 distributionId = totalDistributions;
        
        distributions[distributionId] = Distribution({
            id: distributionId,
            grantId: grantId,
            recipient: recipient,
            amount: distributionAmount,
            charityAmount: charityAmount,
            timestamp: block.timestamp,
            executed: false,
            transactionHash: ""
        });
        
        recipientDistributions[recipient].push(distributionId);
        
        // Execute the distribution
        _executeDistribution(distributionId);
        
        return distributionId;
    }

    /**
     * @dev Execute distribution from treasury wallet
     * @param distributionId ID of the distribution
     */
    function executeDistributionFromTreasury(uint256 distributionId) 
        external 
        onlyTreasuryWallet 
        distributionExists(distributionId) 
        distributionNotExecuted(distributionId) 
        whenNotPaused 
    {
        Distribution storage dist = distributions[distributionId];
        
        // Check treasury wallet limits
        TreasuryWallet storage treasury = treasuryWallets[msg.sender];
        require(
            treasury.dailyUsed + dist.amount <= treasury.dailyLimit,
            "Daily limit exceeded"
        );
        require(
            treasury.monthlyUsed + dist.amount <= treasury.monthlyLimit,
            "Monthly limit exceeded"
        );
        
        // Update treasury wallet usage
        treasury.dailyUsed += dist.amount;
        treasury.monthlyUsed += dist.amount;
        treasury.lastDistribution = block.timestamp;
        
        _executeDistribution(distributionId);
    }

    /**
     * @dev Create and execute distribution batch
     * @param grantIds Array of grant IDs
     * @param recipients Array of recipient addresses
     * @param amounts Array of amounts
     */
    function executeDistributionBatch(
        uint256[] memory grantIds,
        address[] memory recipients,
        uint256[] memory amounts
    ) external onlyTreasuryWallet whenNotPaused returns (uint256) {
        require(
            grantIds.length == recipients.length && 
            recipients.length == amounts.length,
            "Arrays length mismatch"
        );
        require(grantIds.length > 0, "Empty batch");
        require(grantIds.length <= 50, "Batch too large");
        
        uint256 totalAmount = 0;
        uint256 totalCharityAmount = 0;
        
        // Calculate total amounts
        for (uint256 i = 0; i < amounts.length; i++) {
            totalAmount += amounts[i];
            totalCharityAmount += (amounts[i] * charityFee) / FEE_DENOMINATOR;
        }
        
        // Check treasury wallet limits
        TreasuryWallet storage treasury = treasuryWallets[msg.sender];
        require(
            treasury.dailyUsed + totalAmount <= treasury.dailyLimit,
            "Daily limit exceeded"
        );
        require(
            treasury.monthlyUsed + totalAmount <= treasury.monthlyLimit,
            "Monthly limit exceeded"
        );
        
        // Create batch
        uint256 batchId = _createDistributionBatch(grantIds, totalAmount);
        
        // Execute distributions
        for (uint256 i = 0; i < grantIds.length; i++) {
            uint256 distributionId = _createDistribution(
                grantIds[i],
                recipients[i],
                amounts[i]
            );
            _executeDistribution(distributionId);
        }
        
        // Update treasury wallet usage
        treasury.dailyUsed += totalAmount;
        treasury.monthlyUsed += totalAmount;
        treasury.lastDistribution = block.timestamp;
        
        // Mark batch as executed
        distributionBatches[batchId].executed = true;
        distributionBatches[batchId].batchHash = _generateBatchHash(batchId);
        
        emit DistributionBatchExecuted(batchId, totalAmount, totalCharityAmount);
        
        return batchId;
    }

    /**
     * @dev Add treasury wallet
     * @param wallet Address of the treasury wallet
     * @param dailyLimit Daily distribution limit
     * @param monthlyLimit Monthly distribution limit
     */
    function addTreasuryWallet(
        address wallet,
        uint256 dailyLimit,
        uint256 monthlyLimit
    ) external onlyOwner {
        require(wallet != address(0), "Invalid wallet address");
        require(dailyLimit > 0, "Invalid daily limit");
        require(monthlyLimit > 0, "Invalid monthly limit");
        require(monthlyLimit >= dailyLimit, "Monthly limit must be >= daily limit");
        
        treasuryWallets[wallet] = TreasuryWallet({
            wallet: wallet,
            balance: 0,
            lastDistribution: 0,
            active: true,
            dailyLimit: dailyLimit,
            monthlyLimit: monthlyLimit,
            dailyUsed: 0,
            monthlyUsed: 0
        });
        
        if (mainTreasuryWallet == address(0)) {
            mainTreasuryWallet = wallet;
        }
        
        emit TreasuryWalletAdded(wallet, dailyLimit, monthlyLimit);
    }

    /**
     * @dev Update treasury wallet limits
     * @param wallet Address of the treasury wallet
     * @param dailyLimit New daily limit
     * @param monthlyLimit New monthly limit
     */
    function updateTreasuryWalletLimits(
        address wallet,
        uint256 dailyLimit,
        uint256 monthlyLimit
    ) external onlyOwner {
        require(treasuryWallets[wallet].active, "Treasury wallet not found");
        require(dailyLimit > 0, "Invalid daily limit");
        require(monthlyLimit > 0, "Invalid monthly limit");
        require(monthlyLimit >= dailyLimit, "Monthly limit must be >= daily limit");
        
        TreasuryWallet storage treasury = treasuryWallets[wallet];
        treasury.dailyLimit = dailyLimit;
        treasury.monthlyLimit = monthlyLimit;
        
        emit TreasuryWalletUpdated(wallet, dailyLimit, monthlyLimit);
    }

    /**
     * @dev Reset daily limits for all treasury wallets
     */
    function resetDailyLimits() external onlyOwner {
        for (uint256 i = 0; i < _getTreasuryWalletCount(); i++) {
            address wallet = _getTreasuryWalletByIndex(i);
            if (treasuryWallets[wallet].active) {
                treasuryWallets[wallet].dailyUsed = 0;
            }
        }
    }

    /**
     * @dev Reset monthly limits for all treasury wallets
     */
    function resetMonthlyLimits() external onlyOwner {
        for (uint256 i = 0; i < _getTreasuryWalletCount(); i++) {
            address wallet = _getTreasuryWalletByIndex(i);
            if (treasuryWallets[wallet].active) {
                treasuryWallets[wallet].monthlyUsed = 0;
            }
        }
    }

    /**
     * @dev Set grants contract address
     * @param _grantsContract New grants contract address
     */
    function setGrantsContract(address _grantsContract) external onlyOwner {
        require(_grantsContract != address(0), "Invalid grants contract");
        grantsContract = _grantsContract;
    }

    /**
     * @dev Set charity wallet
     * @param _charityWallet New charity wallet address
     */
    function setCharityWallet(address _charityWallet) external onlyOwner {
        require(_charityWallet != address(0), "Invalid charity wallet");
        charityWallet = _charityWallet;
    }

    /**
     * @dev Set charity fee
     * @param _charityFee New charity fee in basis points
     */
    function setCharityFee(uint256 _charityFee) external onlyOwner {
        require(_charityFee <= 1000, "Charity fee cannot exceed 10%");
        charityFee = _charityFee;
    }

    /**
     * @dev Set distribution limits
     * @param _minAmount Minimum distribution amount
     * @param _maxAmount Maximum distribution amount
     */
    function setDistributionLimits(uint256 _minAmount, uint256 _maxAmount) external onlyOwner {
        require(_minAmount < _maxAmount, "Invalid limits");
        minDistributionAmount = _minAmount;
        maxDistributionAmount = _maxAmount;
    }

    /**
     * @dev Pause or unpause the contract
     * @param _paused New pause state
     */
    function setPaused(bool _paused) external onlyOwner {
        paused = _paused;
    }

    /**
     * @dev Get distribution details
     * @param distributionId ID of the distribution
     * @return Distribution details
     */
    function getDistribution(uint256 distributionId) external view returns (Distribution memory) {
        return distributions[distributionId];
    }

    /**
     * @dev Get treasury wallet details
     * @param wallet Address of the treasury wallet
     * @return Treasury wallet details
     */
    function getTreasuryWallet(address wallet) external view returns (TreasuryWallet memory) {
        return treasuryWallets[wallet];
    }

    /**
     * @dev Get distribution batch details
     * @param batchId ID of the batch
     * @return Distribution batch details
     */
    function getDistributionBatch(uint256 batchId) external view returns (DistributionBatch memory) {
        return distributionBatches[batchId];
    }

    /**
     * @dev Get recipient distributions
     * @param recipient Address of the recipient
     * @return Array of distribution IDs
     */
    function getRecipientDistributions(address recipient) external view returns (uint256[] memory) {
        return recipientDistributions[recipient];
    }

    /**
     * @dev Check if treasury wallet can distribute amount
     * @param wallet Address of the treasury wallet
     * @param amount Amount to distribute
     * @return True if can distribute
     */
    function canDistribute(address wallet, uint256 amount) external view returns (bool) {
        TreasuryWallet storage treasury = treasuryWallets[wallet];
        if (!treasury.active) return false;
        
        return (
            treasury.dailyUsed + amount <= treasury.dailyLimit &&
            treasury.monthlyUsed + amount <= treasury.monthlyLimit
        );
    }

    // Internal functions
    function _executeDistribution(uint256 distributionId) internal {
        Distribution storage dist = distributions[distributionId];
        require(!dist.executed, "Distribution already executed");
        
        dist.executed = true;
        dist.transactionHash = _generateTransactionHash(distributionId);
        
        totalDistributed += dist.amount;
        totalCharityAmount += dist.charityAmount;
        
        // Transfer funds
        payable(dist.recipient).transfer(dist.amount);
        payable(charityWallet).transfer(dist.charityAmount);
        
        emit DistributionExecuted(
            distributionId,
            dist.grantId,
            dist.recipient,
            dist.amount,
            dist.charityAmount
        );
        emit CharityFeePaid(distributionId, dist.charityAmount);
    }

    function _createDistribution(
        uint256 grantId,
        address recipient,
        uint256 amount
    ) internal returns (uint256) {
        uint256 charityAmount = (amount * charityFee) / FEE_DENOMINATOR;
        uint256 distributionAmount = amount - charityAmount;
        
        totalDistributions++;
        uint256 distributionId = totalDistributions;
        
        distributions[distributionId] = Distribution({
            id: distributionId,
            grantId: grantId,
            recipient: recipient,
            amount: distributionAmount,
            charityAmount: charityAmount,
            timestamp: block.timestamp,
            executed: false,
            transactionHash: ""
        });
        
        recipientDistributions[recipient].push(distributionId);
        
        return distributionId;
    }

    function _createDistributionBatch(
        uint256[] memory grantIds,
        uint256 totalAmount
    ) internal returns (uint256) {
        uint256 batchId = _getNextBatchId();
        
        distributionBatches[batchId] = DistributionBatch({
            batchId: batchId,
            grantIds: grantIds,
            totalAmount: totalAmount,
            totalCharityAmount: (totalAmount * charityFee) / FEE_DENOMINATOR,
            timestamp: block.timestamp,
            executed: false,
            batchHash: ""
        });
        
        emit DistributionBatchCreated(batchId, grantIds, totalAmount);
        
        return batchId;
    }

    function _generateTransactionHash(uint256 distributionId) internal view returns (string memory) {
        return string(abi.encodePacked(
            "0x",
            _toHexString(distributionId),
            _toHexString(block.timestamp)
        ));
    }

    function _generateBatchHash(uint256 batchId) internal view returns (string memory) {
        return string(abi.encodePacked(
            "0x",
            _toHexString(batchId),
            _toHexString(block.timestamp)
        ));
    }

    function _toHexString(uint256 value) internal pure returns (string memory) {
        if (value == 0) return "0";
        
        uint256 temp = value;
        uint256 digits;
        while (temp != 0) {
            digits++;
            temp >>= 4;
        }
        
        bytes memory buffer = new bytes(digits);
        while (value != 0) {
            digits -= 1;
            buffer[digits] = bytes1(uint8(48 + uint8(value & 0xf)));
            if (uint8(value & 0xf) > 9) {
                buffer[digits] = bytes1(uint8(87 + uint8(value & 0xf)));
            }
            value >>= 4;
        }
        
        return string(buffer);
    }

    function _getNextBatchId() internal view returns (uint256) {
        // Simple implementation - in production use a more sophisticated approach
        return block.timestamp;
    }

    function _getTreasuryWalletCount() internal view returns (uint256) {
        // This is a simplified implementation
        // In production, maintain a separate array of treasury wallets
        return 10; // Placeholder
    }

    function _getTreasuryWalletByIndex(uint256 index) internal view returns (address) {
        // This is a simplified implementation
        // In production, maintain a separate array of treasury wallets
        return address(0); // Placeholder
    }

    /**
     * @dev Emergency withdraw function for owner
     */
    function emergencyWithdraw() external onlyOwner {
        payable(owner()).transfer(address(this).balance);
    }

    /**
     * @dev Receive function to accept ETH
     */
    receive() external payable {}
}
