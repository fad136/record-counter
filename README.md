# record-counter

A very simple Go CLI to count how many records a sObject has in a Salesforce org.

## Usage
1. Navigate to a salesforce project folder
2. Create a .env file with the following variables:
```.env
SF_INSTANCE_URL="<INSTANCE_URL>"
SF_ACCESS_TOKEN="<ACCESS_TOKEN>"
API_VERSION="60.0"
```
You can find this information by running the following command:
```bash
sf org display --json
```
3. Build the go binary running the following command in the record-counter repository after cloning it:
```bash
go build .
```
4. Navigate to a salesforce project folder and run
```bash
/path/to/record-counter ObjectApiName
```

## Note
This is a didactic project, mostly for me to practice Go and Salesforce integration. Since the project is small and the code is not clever, it can be used to study these topics, mainly to see how to set up a very simple Salesforce integration without using client libraries.
