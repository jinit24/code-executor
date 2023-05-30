# Security Concerns

## Requirements
1. Networking - Prevent access to rest of the internet to download or upload data. Access to be restricted only to backed service. (Done using k8s networking policy)
2. File System Access - Non-root mode, java/python code cannot create/edit/delete files. (Done)

## Implementing file system access Ideas

#### Idea 1
1. We create a new user and assign it read/execute permissions to all files and newly created files in /tmp.   
2. Root user creates initial java/python file from input in /tmp/xyz.
3. new user executes and returns response.
4. But assigning the permissions is turning out to be very tricky.

### Idea 2
1. Need to make sure all files by default can be accessed only by root. (Done)
2. Root user creates initial java/python file from input in /tmp/xyz. (Done)
3. Now create a new user and assign it read/execute access to only this file. (Done)
4. Execute code as new user. (Done)
5. Delete new user. (Done)
6. Return response. (Done)

NEEDS VERIFICATION - Added security_test

### Idea 3
1. Using k8s security context - https://kubernetes.io/docs/tasks/configure-pod-container/security-context/
2. This might be useful as well - https://kubernetes.io/docs/tutorials/security/apparmor/

## Useful feature 
1. Audit logging https://kubernetes.io/docs/tasks/debug/debug-cluster/audit/
2. Using RedHat Linux - https://www.redhat.com/sysadmin/mastering-systemd

## Questions
1. On what level would it be preferable kubernetes or docker?
2. Check how much slow down is this causing?