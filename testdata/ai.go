// testdata/ai.go
package main

import (
	"fmt"
	"server/core"
	"server/flags"
	"server/global"
	"server/service/ai_service"
)

func main() {
	flags.Parse()
	// ReadConf读取配置文件
	global.Config = core.ReadConf()
	core.InitLogrus()
	msg, err := ai_service.Chat("给大家分享我整理的Java高频面试题，有小伙伴靠他拿到字节offer了。\n\nJava基础面试题\nJava的特点\nJava 与 C++ 的区别\nJDK/JRE/JVM三者的关系\nJava程序是编译执行还是解释执行？\n面向对象和面向过程的区别？\n面向对象有哪些特性？\n数组到底是不是对象？\nJava的基本数据类型有哪些？\n为什么不能用浮点型表示金额？\n什么是值传递和引用传递？\n了解Java的包装类型吗？为什么需要包装类？\n自动装箱和拆箱\nString 为什么不可变？\n为何JDK9要将String的底层实现由char[]改成byte[]?\nString, StringBuffer 和 StringBuilder区别\n什么是StringJoiner？\nString 类的常用方法有哪些？\nnew String()会创建几个对象？\n什么是字符串常量池？\nString最大长度是多少？\nObject常用方法有哪些？\n讲讲深拷贝和浅拷贝？\n两个对象的hashCode()相同，则 equals()是否也一定为 true？\nJava创建对象有几种方式？\n说说类实例化的顺序\nequals和==有什么区别？\n常见的关键字有哪些？\nfinal, finally, finalize 的区别\nfinal关键字的作用？\n方法重载和重写的区别？\n接口与抽象类区别？\n常见的Exception有哪些？\nError和Exception的区别？\n运行时异常和非运行时异常（checked）的区别？\nthrow和throws的区别？\n通过故事讲清楚NIO\nBIO/NIO/AIO区别的区别？\n守护线程是什么？\nJava支持多继承吗？\n如何实现对象克隆？\n同步和异步的区别？\n阻塞和非阻塞的区别？\nJava8的新特性有哪些？\n序列化和反序列化\n什么时候需要用到序列化和反序列化呢?\n实现序列化和反序列化为什么要实现 Serializable 接口?\n实现 Serializable 接口之后，为什么还要显示指定 serialVersionUID 的值?\nstatic 属性为什么不会被序列化?\ntransient关键字的作用？\n什么是反射？\n反射有哪些应用场景呢？\n讲讲什么是泛型？\n如何停止一个正在运行的线程？\n什么是跨域？\n跨域问题怎么解决呢？\nPS：双击屏幕可以点赞收藏，记得帮我点个赞哦~\nJava集合面试题\n常见的集合有哪些？\nList 、Set和Map 的区别\nArrayList 了解吗？\nArrayList 的扩容机制？\n怎么在遍历 ArrayList 时移除一个元素？\nArraylist 和 Vector 的区别\nArraylist 与 LinkedList的区别\nHashMap\n解决hash冲突的办法有哪些？HashMap用的哪种？\n使用的hash算法？\n为什么建议设置HashMap的容量？\n扩容过程？\nput方法流程？\n红黑树的特点？\n在解决 hash 冲突的时候，为什么选择先用链表，再转红黑树?\nHashMap 的长度为什么是 2 的幂次方？\nHashMap默认加载因子是多少？为什么是 0.75？\n一般用什么作为HashMap的key?\nHashMap为什么线程不安全？\nHashMap和HashTable的区别？\nLinkedHashMap底层原理？\n讲一下TreeMap？\nHashSet底层原理？\nHashSet、LinkedHashSet 和 TreeSet 的区别？\n什么是fail fast？\n什么是fail safe？\n讲一下ArrayDeque？\n哪些集合类是线程安全的？哪些不安全？\n迭代器 Iterator 是什么？\nIterator 和 ListIterator 有什么区别？\n如何让一个集合不能被修改？\n并发容器\nConcurrentHashMap\nput执行流程？\n怎么扩容？\nConcurrentHashMap 和 Hashtable 的区别？\nCopyOnWrite\nCopyOnWriteArrayList\nConcurrentLinkedQueue\n阻塞队列\nJDK提供的阻塞队列\n原理\n本文已经收录到Github仓库，该仓库包含计算机基础、Java基础、多线程、JVM、数据库、Redis、Spring、Mybatis、SpringMVC、SpringBoot、分布式、微服务、设计模式、架构、校招社招分享等核心知识点，欢迎star~\nGithub地址：https://github.com/Tyson0314/Java-learning\nJava并发面试题\n为什么平时都是使用线程池创建线程，直接new一个线程不好吗？\n为什么使用线程池？\n线程池执行原理？\n线程池参数有哪些？\n线程池大小怎么设置？\n线程池的类型有哪些？适用场景？\n进程线程\n线程的生命周期\n讲讲线程中断？\n创建线程有哪几种方式？\n什么是线程死锁？\n线程死锁怎么产生？怎么避免？\n线程run和start的区别？\n线程都有哪些方法？\nvolatile底层原理\nsynchronized的用法有哪些?\nsynchronized的作用有哪些？\nsynchronized 底层实现原理？\nvolatile和synchronized的区别是什么？\nReentrantLock和synchronized区别\nwait()和sleep()的异同点？\nRunnable和Callable有什么区别？\n线程执行顺序怎么控制？\n守护线程是什么？\n线程间通信方式\nThreadLocal\nThreadLocal原理\nThreadLocal内存泄漏的原因？\nThreadLocal使用场景有哪些？\nAQS原理\nReentrantLock 是如何实现可重入性的?\n锁的分类\n公平锁与非公平锁\n共享式与独占式锁\n悲观锁与乐观锁\n乐观锁有什么问题?\n什么是CAS？\nCAS存在的问题？\n并发工具\nCountDownLatch\nCyclicBarrier\nCyclicBarrier和CountDownLatch区别\nSemaphore\n原子类\n基本类型原子类\n数组类型原子类\n引用类型原子类\n为什么要使用Executor线程池框架呢？\n如何停止一个正在运行的线程？\n什么是Daemon线程？\nSynchronizedMap和ConcurrentHashMap有什么区别？\n怎么判断线程池的任务是不是执行完了？\nJVM面试题\n什么是JVM？\n讲一下JVM内存结构？\nJava对象的定位方式\n说一下堆栈的区别？\n什么情况下会发生栈溢出？\n类文件结构\n什么是类加载？类加载的过程？\n什么是双亲委派模型？\n为什么需要双亲委派模型？\n什么是类加载器，类加载器有哪些?\n类的实例化顺序？\n如何判断一个对象是否存活？\n可作为GC Roots的对象有哪些？\n什么情况下类会被卸载？\n强引用、软引用、弱引用、虚引用是什么，有什么区别？\nGC是什么？为什么要GC？\nMinor GC 和 Full GC的区别？\n内存的分配策略？\nFull GC 的触发条件？\n垃圾回收算法有哪些？\n有哪些垃圾回收器？\n常用的 JVM 调优的命令都有哪些？\n对象头了解吗？\nObject o = new Object()占用多少个字节？\nmain方法执行过程\n对象创建过程\n如何排查 OOM 的问题？\n什么是内存溢出和内存泄露？\nMySQL面试题\n事务的四大特性？\n数据库的三大范式\n事务隔离级别有哪些？\n生产环境数据库一般用的什么隔离级别呢？\n编码和字符集的关系\nutf8和utf8mb4的区别\n什么是索引？\n索引的优缺点？\n索引的作用？\n什么情况下需要建索引？\n什么情况下不建索引？\n索引的数据结构\nHash索引和B+树索引的区别？\n为什么B+树比B树更适合实现数据库索引？\n索引有什么分类？\n什么是最左匹配原则？\n什么是聚集索引？\n什么是覆盖索引？\n索引的设计原则？\n索引什么时候会失效？\n什么是前缀索引？\n索引下推\n常见的存储引擎有哪些？\nMyISAM和InnoDB的区别？\nMySQL有哪些锁？\nMVCC 实现原理？\n快照读和当前读\n共享锁和排他锁")
	fmt.Println(msg, err)
	//msgChan, err := ai_service.ChatStream("关于哈德基督教的文章")
	//if err != nil {
	//	fmt.Println(err)
	//	return
	//}
	//for s := range msgChan {
	//	fmt.Printf(s)
	//}
}
