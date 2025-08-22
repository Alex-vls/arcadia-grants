// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "@openzeppelin/contracts/access/Ownable.sol";
import "@openzeppelin/contracts/security/ReentrancyGuard.sol";
import "@openzeppelin/contracts/utils/Strings.sol";

/**
 * @title ArcadiaGrants
 * @dev Smart contract for managing grants on Arcadia blockchain
 * @author VELES EMPIRE
 */
contract ArcadiaGrants is Ownable, ReentrancyGuard {
    using Strings for uint256;

    // Structs
    struct Grant {
        uint256 id;
        string title;
        string description;
        address applicant;
        uint256 requestedAmount;
        uint256 approvedAmount;
        GrantType grantType;
        GrantStatus status;
        uint256 createdAt;
        uint256 votingEndTime;
        uint256 distributionTime;
        string metadata;
        bool isActive;
    }

    struct Vote {
        address voter;
        uint256 weight;
        bool approved;
        uint256 timestamp;
        string reason;
    }

    struct VotingSession {
        uint256 grantId;
        uint256 startTime;
        uint256 endTime;
        uint256 totalWeight;
        uint256 approvalThreshold;
        uint256 yesVotes;
        uint256 noVotes;
        bool active;
        bool finalized;
    }

    // Enums
    enum GrantType { 
        Private,      // Частные гранты
        Investment,   // Инвестиционные гранты
        Distribution  // Распределительные гранты
    }
    
    enum GrantStatus { 
        Draft,        // Черновик
        Submitted,    // Подана заявка
        Voting,       // Голосование
        Approved,     // Одобрена
        Rejected,     // Отклонена
        Funded,       // Финансирована
        Completed,    // Завершена
        Cancelled     // Отменена
    }

    // State variables
    mapping(uint256 => Grant) public grants;
    mapping(uint256 => VotingSession) public votingSessions;
    mapping(uint256 => mapping(address => Vote)) public votes;
    mapping(address => uint256[]) public userGrants;
    mapping(address => uint256) public userGrantCount;
    mapping(address => uint256) public voterWeight;
    
    uint256 public totalGrants;
    uint256 public totalDistributed;
    uint256 public charityFee = 250; // 2.5% (250 basis points)
    uint256 public constant FEE_DENOMINATOR = 10000;
    
    address public charityWallet;
    address public votingContract;
    address public distributionContract;
    
    uint256 public minVotingDuration = 7 days;
    uint256 public maxVotingDuration = 30 days;
    uint256 public approvalThreshold = 6000; // 60% (6000 basis points)
    
    bool public paused = false;

    // Events
    event GrantCreated(
        uint256 indexed grantId,
        address indexed applicant,
        GrantType grantType,
        uint256 requestedAmount,
        string title
    );
    
    event GrantUpdated(
        uint256 indexed grantId,
        GrantStatus status,
        uint256 approvedAmount
    );
    
    event VoteCast(
        uint256 indexed grantId,
        address indexed voter,
        uint256 weight,
        bool approved,
        string reason
    );
    
    event VotingStarted(
        uint256 indexed grantId,
        uint256 startTime,
        uint256 endTime,
        uint256 approvalThreshold
    );
    
    event VotingEnded(
        uint256 indexed grantId,
        bool approved,
        uint256 yesVotes,
        uint256 noVotes
    );
    
    event GrantFunded(
        uint256 indexed grantId,
        uint256 amount,
        uint256 charityAmount
    );
    
    event CharityFeePaid(
        uint256 indexed grantId,
        uint256 amount
    );
    
    event VoterWeightUpdated(
        address indexed voter,
        uint256 newWeight
    );
    
    event ContractPaused(bool paused);

    // Modifiers
    modifier whenNotPaused() {
        require(!paused, "Contract is paused");
        _;
    }

    modifier onlyGrantOwner(uint256 grantId) {
        require(
            grants[grantId].applicant == msg.sender,
            "Only grant owner can perform this action"
        );
        _;
    }

    modifier grantExists(uint256 grantId) {
        require(
            grants[grantId].createdAt != 0,
            "Grant does not exist"
        );
        _;
    }

    modifier grantNotFinalized(uint256 grantId) {
        require(
            grants[grantId].status != GrantStatus.Funded &&
            grants[grantId].status != GrantStatus.Completed &&
            grants[grantId].status != GrantStatus.Cancelled,
            "Grant is already finalized"
        );
        _;
    }

    modifier onlyVotingContract() {
        require(
            msg.sender == votingContract,
            "Only voting contract can call this function"
        );
        _;
    }

    modifier onlyDistributionContract() {
        require(
            msg.sender == distributionContract,
            "Only distribution contract can call this function"
        );
        _;
    }

    constructor(address _charityWallet) Ownable(msg.sender) {
        require(_charityWallet != address(0), "Invalid charity wallet");
        charityWallet = _charityWallet;
    }

    /**
     * @dev Create a new grant
     * @param title Grant title
     * @param description Grant description
     * @param requestedAmount Requested amount in wei
     * @param grantType Type of grant
     * @param metadata Additional metadata (JSON string)
     */
    function createGrant(
        string memory title,
        string memory description,
        uint256 requestedAmount,
        GrantType grantType,
        string memory metadata
    ) external whenNotPaused returns (uint256) {
        require(bytes(title).length > 0, "Title cannot be empty");
        require(bytes(description).length > 0, "Description cannot be empty");
        require(requestedAmount > 0, "Amount must be greater than 0");
        
        totalGrants++;
        uint256 grantId = totalGrants;
        
        grants[grantId] = Grant({
            id: grantId,
            title: title,
            description: description,
            applicant: msg.sender,
            requestedAmount: requestedAmount,
            approvedAmount: 0,
            grantType: grantType,
            status: GrantStatus.Draft,
            createdAt: block.timestamp,
            votingEndTime: 0,
            distributionTime: 0,
            metadata: metadata,
            isActive: true
        });
        
        userGrants[msg.sender].push(grantId);
        userGrantCount[msg.sender]++;
        
        emit GrantCreated(grantId, msg.sender, grantType, requestedAmount, title);
        
        return grantId;
    }

    /**
     * @dev Submit a grant for voting
     * @param grantId ID of the grant to submit
     */
    function submitGrant(uint256 grantId) 
        external 
        onlyGrantOwner(grantId) 
        grantExists(grantId) 
        grantNotFinalized(grantId) 
        whenNotPaused 
    {
        Grant storage grant = grants[grantId];
        require(grant.status == GrantStatus.Draft, "Grant must be in draft status");
        
        grant.status = GrantStatus.Submitted;
        
        emit GrantUpdated(grantId, GrantStatus.Submitted, 0);
    }

    /**
     * @dev Start voting for a grant
     * @param grantId ID of the grant
     * @param votingDuration Duration of voting in seconds
     */
    function startVoting(uint256 grantId, uint256 votingDuration) 
        external 
        onlyOwner 
        grantExists(grantId) 
        grantNotFinalized(grantId) 
        whenNotPaused 
    {
        Grant storage grant = grants[grantId];
        require(grant.status == GrantStatus.Submitted, "Grant must be submitted");
        require(
            votingDuration >= minVotingDuration && 
            votingDuration <= maxVotingDuration,
            "Invalid voting duration"
        );
        
        grant.status = GrantStatus.Voting;
        grant.votingEndTime = block.timestamp + votingDuration;
        
        votingSessions[grantId] = VotingSession({
            grantId: grantId,
            startTime: block.timestamp,
            endTime: block.timestamp + votingDuration,
            totalWeight: 0,
            approvalThreshold: approvalThreshold,
            yesVotes: 0,
            noVotes: 0,
            active: true,
            finalized: false
        });
        
        emit VotingStarted(grantId, block.timestamp, block.timestamp + votingDuration, approvalThreshold);
        emit GrantUpdated(grantId, GrantStatus.Voting, 0);
    }

    /**
     * @dev Cast a vote for a grant
     * @param grantId ID of the grant
     * @param approved Whether to approve the grant
     * @param reason Reason for the vote
     */
    function vote(
        uint256 grantId,
        bool approved,
        string memory reason
    ) external whenNotPaused {
        require(grantExists(grantId), "Grant does not exist");
        require(grants[grantId].status == GrantStatus.Voting, "Grant is not in voting");
        require(votingSessions[grantId].active, "Voting is not active");
        require(block.timestamp < votingSessions[grantId].endTime, "Voting has ended");
        require(voterWeight[msg.sender] > 0, "No voting weight");
        require(votes[grantId][msg.sender].timestamp == 0, "Already voted");
        
        uint256 weight = voterWeight[msg.sender];
        
        votes[grantId][msg.sender] = Vote({
            voter: msg.sender,
            weight: weight,
            approved: approved,
            timestamp: block.timestamp,
            reason: reason
        });
        
        votingSessions[grantId].totalWeight += weight;
        
        if (approved) {
            votingSessions[grantId].yesVotes += weight;
        } else {
            votingSessions[grantId].noVotes += weight;
        }
        
        emit VoteCast(grantId, msg.sender, weight, approved, reason);
    }

    /**
     * @dev Finalize voting for a grant
     * @param grantId ID of the grant
     */
    function finalizeVoting(uint256 grantId) 
        external 
        grantExists(grantId) 
        whenNotPaused 
    {
        VotingSession storage session = votingSessions[grantId];
        require(session.active, "Voting is not active");
        require(block.timestamp >= session.endTime, "Voting has not ended");
        require(!session.finalized, "Voting already finalized");
        
        session.active = false;
        session.finalized = true;
        
        bool approved = session.yesVotes * FEE_DENOMINATOR >= session.totalWeight * session.approvalThreshold;
        
        Grant storage grant = grants[grantId];
        
        if (approved) {
            grant.status = GrantStatus.Approved;
            grant.approvedAmount = grant.requestedAmount;
        } else {
            grant.status = GrantStatus.Rejected;
        }
        
        emit VotingEnded(grantId, approved, session.yesVotes, session.noVotes);
        emit GrantUpdated(grantId, grant.status, grant.approvedAmount);
    }

    /**
     * @dev Fund an approved grant
     * @param grantId ID of the grant
     */
    function fundGrant(uint256 grantId) 
        external 
        onlyDistributionContract 
        grantExists(grantId) 
        whenNotPaused 
    {
        Grant storage grant = grants[grantId];
        require(grant.status == GrantStatus.Approved, "Grant must be approved");
        require(grant.approvedAmount > 0, "No approved amount");
        
        uint256 charityAmount = (grant.approvedAmount * charityFee) / FEE_DENOMINATOR;
        uint256 grantAmount = grant.approvedAmount - charityAmount;
        
        grant.status = GrantStatus.Funded;
        grant.distributionTime = block.timestamp;
        totalDistributed += grant.approvedAmount;
        
        // Transfer funds
        payable(grant.applicant).transfer(grantAmount);
        payable(charityWallet).transfer(charityAmount);
        
        emit GrantFunded(grantId, grant.approvedAmount, charityAmount);
        emit CharityFeePaid(grantId, charityAmount);
        emit GrantUpdated(grantId, GrantStatus.Funded, grant.approvedAmount);
    }

    /**
     * @dev Update voter weight
     * @param voter Address of the voter
     * @param weight New voting weight
     */
    function updateVoterWeight(address voter, uint256 weight) 
        external 
        onlyOwner 
    {
        require(voter != address(0), "Invalid voter address");
        voterWeight[voter] = weight;
        emit VoterWeightUpdated(voter, weight);
    }

    /**
     * @dev Set voting contract address
     * @param _votingContract Address of the voting contract
     */
    function setVotingContract(address _votingContract) external onlyOwner {
        require(_votingContract != address(0), "Invalid voting contract");
        votingContract = _votingContract;
    }

    /**
     * @dev Set distribution contract address
     * @param _distributionContract Address of the distribution contract
     */
    function setDistributionContract(address _distributionContract) external onlyOwner {
        require(_distributionContract != address(0), "Invalid distribution contract");
        distributionContract = _distributionContract;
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
     * @dev Set charity wallet
     * @param _charityWallet New charity wallet address
     */
    function setCharityWallet(address _charityWallet) external onlyOwner {
        require(_charityWallet != address(0), "Invalid charity wallet");
        charityWallet = _charityWallet;
    }

    /**
     * @dev Set approval threshold
     * @param _approvalThreshold New approval threshold in basis points
     */
    function setApprovalThreshold(uint256 _approvalThreshold) external onlyOwner {
        require(_approvalThreshold <= FEE_DENOMINATOR, "Invalid threshold");
        approvalThreshold = _approvalThreshold;
    }

    /**
     * @dev Pause or unpause the contract
     * @param _paused New pause state
     */
    function setPaused(bool _paused) external onlyOwner {
        paused = _paused;
        emit ContractPaused(_paused);
    }

    /**
     * @dev Get grant details
     * @param grantId ID of the grant
     * @return Grant details
     */
    function getGrant(uint256 grantId) external view returns (Grant memory) {
        return grants[grantId];
    }

    /**
     * @dev Get voting session details
     * @param grantId ID of the grant
     * @return Voting session details
     */
    function getVotingSession(uint256 grantId) external view returns (VotingSession memory) {
        return votingSessions[grantId];
    }

    /**
     * @dev Get vote details
     * @param grantId ID of the grant
     * @param voter Address of the voter
     * @return Vote details
     */
    function getVote(uint256 grantId, address voter) external view returns (Vote memory) {
        return votes[grantId][voter];
    }

    /**
     * @dev Get user grants
     * @param user Address of the user
     * @return Array of grant IDs
     */
    function getUserGrants(address user) external view returns (uint256[] memory) {
        return userGrants[user];
    }

    /**
     * @dev Get grant count for user
     * @param user Address of the user
     * @return Number of grants
     */
    function getUserGrantCount(address user) external view returns (uint256) {
        return userGrantCount[user];
    }

    /**
     * @dev Get voter weight
     * @param voter Address of the voter
     * @return Voting weight
     */
    function getVoterWeight(address voter) external view returns (uint256) {
        return voterWeight[voter];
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
