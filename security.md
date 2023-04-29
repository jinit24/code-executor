# Security Concerns

## Requirements
1. Networking - Prevent access to rest of the internet to download or upload data. Access to be restricted only to backed service.
2. File System Access - Non-root mode, java/python code cannot create/edit/delete files. 

### Implementing file system access Ideas

#### Idea 1
1. We create a new user and assign it read/execute permissions to all files and newly created files in /tmp.   
2. Root user creates initial java/python file from input in /tmp/xyz.
3. new user executes and returns response.
4. But assigning the permissions is turning out to be very tricky.

### Idea 2
0. Need to make sure all files by default can be accessed only by root.
1. Root user creates initial java/python file from input in /tmp/xyz. (Done)
2. Now create a new user and assign it read/execute access to only this file. (Done)
3. Execute code as new user. (Done)
4. Delete new user. (Done)
5. Return response. (Done)


## Useful feature 
1. Audit logging https://kubernetes.io/docs/tasks/debug/debug-cluster/audit/

## Questions
1. On what level would it be preferable kubernetes or docker?
2. Check how much slow down is this causing?