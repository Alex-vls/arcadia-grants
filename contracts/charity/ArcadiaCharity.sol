// SPDX-License-Identifier: MIT
pragma solidity ^0.8.20;

import "@openzeppelin/contracts/access/Ownable.sol";
import "@openzeppelin/contracts/security/ReentrancyGuard.sol";
import "@openzeppelin/contracts/utils/Strings.sol";

/**
 * @title ArcadiaCharity
 * @dev Smart contract for Arcadia Charity Foundation
 * @author VELES EMPIRE
 */
contract ArcadiaCharity is Ownable, ReentrancyGuard {
    using Strings for uint256;

    // Structs
    struct CharityProject {
        uint256 id;
        string name;
        string description;
        string category;
        address beneficiary;
        uint256 targetAmount;
        uint256 collectedAmount;
        uint256 startDate;
        uint256 endDate;
        ProjectStatus status;
        bool active;
        string metadata;
    }

    struct Donation {
        uint256 id;
        uint256 projectId;
        address donor;
        uint256 amount;
        uint256 timestamp;
        string message;
        bool anonymous;
    }

    struct Donor {
        address wallet;
        uint256 totalDonated;
        uint256 donationCount;
        uint256 lastDonation;
        bool verified;
    }

    struct ProjectCategory {
        string name;
        string description;
        uint256 totalProjects;
        uint256 totalCollected;
        bool active;
    }

    // Enums
    enum ProjectStatus {
        Draft,      // Черновик
        Active,     // Активный сбор
        Paused,     // Приостановлен
        Completed,  // Завершен
        Cancelled   // Отменен
    }

    // State variables
    mapping(uint256 => CharityProject) public projects;
    mapping(uint256 => Donation) public donations;
    mapping(address => Donor) public donors;
    mapping(string => ProjectCategory) public categories;
    mapping(address => uint256[]) public donorProjects;
    mapping(uint256 => uint256[]) public projectDonations;
    
    uint256 public totalProjects;
    uint256 public totalDonations;
    uint256 public totalCollected;
    uint256 public totalDonors;
    
    uint256 public minDonationAmount = 0.01 ether; // 0.01 ACD
    uint256 public maxDonationAmount = 10000 ether; // 10,000 ACD
    uint256 public platformFee = 100; // 1% (100 basis points)
    uint256 public constant FEE_DENOMINATOR = 10000;
    
    address public feeCollector;
    address public grantsContract;
    address public distributionContract;
    
    bool public paused = false;

    // Events
    event ProjectCreated(
        uint256 indexed projectId,
        string name,
        string category,
        uint256 targetAmount,
        address indexed beneficiary
    );
    
    event ProjectUpdated(
        uint256 indexed projectId,
        ProjectStatus status,
        uint256 collectedAmount
    );
    
    event DonationReceived(
        uint256 indexed donationId,
        uint256 indexed projectId,
        address indexed donor,
        uint256 amount,
        string message
    );
    
    event ProjectFunded(
        uint256 indexed projectId,
        uint256 totalCollected,
        uint256 platformFee
    );
    
    event CategoryCreated(
        string indexed categoryName,
        string description
    );
    
    event DonorVerified(
        address indexed donor,
        bool verified
    );
    
    event PlatformFeeUpdated(uint256 newFee);
    event FeeCollectorUpdated(address newCollector);
    event ContractPaused(bool paused);

    // Modifiers
    modifier whenNotPaused() {
        require(!paused, "Contract is paused");
        _;
    }

    modifier onlyProjectOwner(uint256 projectId) {
        require(
            projects[projectId].beneficiary == msg.sender,
            "Only project owner can perform this action"
        );
        _;
    }

    modifier projectExists(uint256 projectId) {
        require(
            projects[projectId].startDate != 0,
            "Project does not exist"
        );
        _;
    }

    modifier projectActive(uint256 projectId) {
        require(
            projects[projectId].active && 
            projects[projectId].status == ProjectStatus.Active,
            "Project is not active"
        );
        _;
    }

    modifier onlyGrantsContract() {
        require(
            msg.sender == grantsContract,
            "Only grants contract can call this function"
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

    constructor(address _feeCollector) Ownable(msg.sender) {
        require(_feeCollector != address(0), "Invalid fee collector");
        feeCollector = _feeCollector;
    }

    /**
     * @dev Create a new charity project
     * @param name Project name
     * @param description Project description
     * @param category Project category
     * @param targetAmount Target amount in wei
     * @param endDate End date for fundraising
     * @param metadata Additional metadata (JSON string)
     */
    function createProject(
        string memory name,
        string memory description,
        string memory category,
        uint256 targetAmount,
        uint256 endDate,
        string memory metadata
    ) external whenNotPaused returns (uint256) {
        require(bytes(name).length > 0, "Name cannot be empty");
        require(bytes(description).length > 0, "Description cannot be empty");
        require(bytes(category).length > 0, "Category cannot be empty");
        require(targetAmount > 0, "Target amount must be greater than 0");
        require(endDate > block.timestamp, "End date must be in the future");
        require(categories[category].active, "Category does not exist or inactive");
        
        totalProjects++;
        uint256 projectId = totalProjects;
        
        projects[projectId] = CharityProject({
            id: projectId,
            name: name,
            description: description,
            category: category,
            beneficiary: msg.sender,
            targetAmount: targetAmount,
            collectedAmount: 0,
            startDate: block.timestamp,
            endDate: endDate,
            status: ProjectStatus.Active,
            active: true,
            metadata: metadata
        });
        
        donorProjects[msg.sender].push(projectId);
        categories[category].totalProjects++;
        
        emit ProjectCreated(projectId, name, category, targetAmount, msg.sender);
        
        return projectId;
    }

    /**
     * @dev Donate to a charity project
     * @param projectId ID of the project
     * @param message Optional message
     * @param anonymous Whether to make donation anonymous
     */
    function donate(
        uint256 projectId,
        string memory message,
        bool anonymous
    ) external payable projectExists(projectId) projectActive(projectId) whenNotPaused {
        require(msg.value >= minDonationAmount, "Donation too small");
        require(msg.value <= maxDonationAmount, "Donation too large");
        require(block.timestamp <= projects[projectId].endDate, "Project fundraising ended");
        
        uint256 platformFeeAmount = (msg.value * platformFee) / FEE_DENOMINATOR;
        uint256 donationAmount = msg.value - platformFeeAmount;
        
        totalDonations++;
        uint256 donationId = totalDonations;
        
        donations[donationId] = Donation({
            id: donationId,
            projectId: projectId,
            donor: anonymous ? address(0) : msg.sender,
            amount: donationAmount,
            timestamp: block.timestamp,
            message: message,
            anonymous: anonymous
        });
        
        projectDonations[projectId].push(donationId);
        
        // Update project
        projects[projectId].collectedAmount += donationAmount;
        totalCollected += donationAmount;
        
        // Update donor stats
        if (!anonymous) {
            _updateDonorStats(msg.sender, donationAmount);
        }
        
        // Transfer platform fee
        payable(feeCollector).transfer(platformFeeAmount);
        
        emit DonationReceived(donationId, projectId, anonymous ? address(0) : msg.sender, donationAmount, message);
        
        // Check if project is fully funded
        if (projects[projectId].collectedAmount >= projects[projectId].targetAmount) {
            _completeProject(projectId);
        }
    }

    /**
     * @dev Complete a project and transfer funds
     * @param projectId ID of the project
     */
    function completeProject(uint256 projectId) 
        external 
        onlyProjectOwner(projectId) 
        projectExists(projectId) 
        whenNotPaused 
    {
        require(projects[projectId].status == ProjectStatus.Active, "Project is not active");
        require(block.timestamp > projects[projectId].endDate, "Project fundraising not ended");
        
        _completeProject(projectId);
    }

    /**
     * @dev Withdraw funds from completed project
     * @param projectId ID of the project
     */
    function withdrawProjectFunds(uint256 projectId) 
        external 
        onlyProjectOwner(projectId) 
        projectExists(projectId) 
        whenNotPaused 
    {
        CharityProject storage project = projects[projectId];
        require(project.status == ProjectStatus.Completed, "Project not completed");
        require(project.collectedAmount > 0, "No funds to withdraw");
        
        uint256 amount = project.collectedAmount;
        project.collectedAmount = 0;
        
        payable(project.beneficiary).transfer(amount);
    }

    /**
     * @dev Create a new project category
     * @param name Category name
     * @param description Category description
     */
    function createCategory(
        string memory name,
        string memory description
    ) external onlyOwner {
        require(bytes(name).length > 0, "Category name cannot be empty");
        require(!categories[name].active, "Category already exists");
        
        categories[name] = ProjectCategory({
            name: name,
            description: description,
            totalProjects: 0,
            totalCollected: 0,
            active: true
        });
        
        emit CategoryCreated(name, description);
    }

    /**
     * @dev Update category
     * @param name Category name
     * @param description New description
     * @param active New active status
     */
    function updateCategory(
        string memory name,
        string memory description,
        bool active
    ) external onlyOwner {
        require(categories[name].active, "Category does not exist");
        
        categories[name].description = description;
        categories[name].active = active;
    }

    /**
     * @dev Verify a donor
     * @param donor Address of the donor
     * @param verified Verification status
     */
    function verifyDonor(address donor, bool verified) external onlyOwner {
        require(donor != address(0), "Invalid donor address");
        donors[donor].verified = verified;
        emit DonorVerified(donor, verified);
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
     * @dev Set distribution contract address
     * @param _distributionContract New distribution contract address
     */
    function setDistributionContract(address _distributionContract) external onlyOwner {
        require(_distributionContract != address(0), "Invalid distribution contract");
        distributionContract = _distributionContract;
    }

    /**
     * @dev Set platform fee
     * @param _platformFee New platform fee in basis points
     */
    function setPlatformFee(uint256 _platformFee) external onlyOwner {
        require(_platformFee <= 500, "Platform fee cannot exceed 5%");
        platformFee = _platformFee;
        emit PlatformFeeUpdated(_platformFee);
    }

    /**
     * @dev Set fee collector
     * @param _feeCollector New fee collector address
     */
    function setFeeCollector(address _feeCollector) external onlyOwner {
        require(_feeCollector != address(0), "Invalid fee collector");
        feeCollector = _feeCollector;
        emit FeeCollectorUpdated(_feeCollector);
    }

    /**
     * @dev Set donation limits
     * @param _minAmount Minimum donation amount
     * @param _maxAmount Maximum donation amount
     */
    function setDonationLimits(uint256 _minAmount, uint256 _maxAmount) external onlyOwner {
        require(_minAmount < _maxAmount, "Invalid limits");
        minDonationAmount = _minAmount;
        maxDonationAmount = _maxAmount;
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
     * @dev Get project details
     * @param projectId ID of the project
     * @return Project details
     */
    function getProject(uint256 projectId) external view returns (CharityProject memory) {
        return projects[projectId];
    }

    /**
     * @dev Get donation details
     * @param donationId ID of the donation
     * @return Donation details
     */
    function getDonation(uint256 donationId) external view returns (Donation memory) {
        return donations[donationId];
    }

    /**
     * @dev Get donor details
     * @param donor Address of the donor
     * @return Donor details
     */
    function getDonor(address donor) external view returns (Donor memory) {
        return donors[donor];
    }

    /**
     * @dev Get category details
     * @param name Category name
     * @return Category details
     */
    function getCategory(string memory name) external view returns (ProjectCategory memory) {
        return categories[name];
    }

    /**
     * @dev Get project donations
     * @param projectId ID of the project
     * @return Array of donation IDs
     */
    function getProjectDonations(uint256 projectId) external view returns (uint256[] memory) {
        return projectDonations[projectId];
    }

    /**
     * @dev Get donor projects
     * @param donor Address of the donor
     * @return Array of project IDs
     */
    function getDonorProjects(address donor) external view returns (uint256[] memory) {
        return donorProjects[donor];
    }

    /**
     * @dev Get project progress percentage
     * @param projectId ID of the project
     * @return Progress percentage (0-100)
     */
    function getProjectProgress(uint256 projectId) external view returns (uint256) {
        CharityProject storage project = projects[projectId];
        if (project.targetAmount == 0) return 0;
        
        return (project.collectedAmount * 100) / project.targetAmount;
    }

    /**
     * @dev Check if project is fully funded
     * @param projectId ID of the project
     * @return True if fully funded
     */
    function isProjectFullyFunded(uint256 projectId) external view returns (bool) {
        CharityProject storage project = projects[projectId];
        return project.collectedAmount >= project.targetAmount;
    }

    // Internal functions
    function _completeProject(uint256 projectId) internal {
        CharityProject storage project = projects[projectId];
        project.status = ProjectStatus.Completed;
        project.active = false;
        
        categories[project.category].totalCollected += project.collectedAmount;
        
        emit ProjectFunded(projectId, project.collectedAmount, (project.collectedAmount * platformFee) / FEE_DENOMINATOR);
        emit ProjectUpdated(projectId, ProjectStatus.Completed, project.collectedAmount);
    }

    function _updateDonorStats(address donor, uint256 amount) internal {
        if (donors[donor].totalDonated == 0) {
            totalDonors++;
        }
        
        donors[donor].totalDonated += amount;
        donors[donor].donationCount++;
        donors[donor].lastDonation = block.timestamp;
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
