const hre = require("hardhat");

async function main() {
  const [deployer] = await hre.ethers.getSigners();
  console.log("Deploying with account:", deployer.address);

  const Anchor = await hre.ethers.getContractFactory("Anchor");
  const anchor = await Anchor.deploy();
  await anchor.deployed();

  console.log("Anchor deployed to:", anchor.address);
  console.log("Export ANCHOR_ADDRESS=", anchor.address);
}

main()
  .then(() => process.exit(0))
  .catch((err) => {
    console.error(err);
    process.exit(1);
  });
